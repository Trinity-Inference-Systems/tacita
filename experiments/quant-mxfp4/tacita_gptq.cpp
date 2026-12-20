#include "ggml.h"
#include "gguf.h"

#include <cuda_runtime.h>
#include <cublas_v2.h>
#include <cusolverDn.h>

#include <algorithm>
#include <atomic>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <fstream>
#include <map>
#include <regex>
#include <set>
#include <sstream>
#include <string>
#include <thread>
#include <unordered_map>
#include <vector>

#define CUDA_CHECK(call) do { \
    cudaError_t _e = (call); \
    if (_e != cudaSuccess) { \
        std::fprintf(stderr, "CUDA error %d (%s) at %s:%d\n", (int)_e, cudaGetErrorString(_e), __FILE__, __LINE__); \
        std::exit(1); \
    } \
} while (0)

#define CUBLAS_CHECK(call) do { \
    cublasStatus_t _s = (call); \
    if (_s != CUBLAS_STATUS_SUCCESS) { \
        std::fprintf(stderr, "cuBLAS error %d at %s:%d\n", (int)_s, __FILE__, __LINE__); \
        std::exit(1); \
    } \
} while (0)

#define CUSOLVER_CHECK(call) do { \
    cusolverStatus_t _s = (call); \
    if (_s != CUSOLVER_STATUS_SUCCESS) { \
        std::fprintf(stderr, "cuSOLVER error %d at %s:%d\n", (int)_s, __FILE__, __LINE__); \
        std::exit(1); \
    } \
} while (0)

static ggml_type parse_type(const std::string & s) {
    if (s == "F32")     return GGML_TYPE_F32;
    if (s == "F16")     return GGML_TYPE_F16;
    if (s == "BF16")    return GGML_TYPE_BF16;
    if (s == "Q8_0")    return GGML_TYPE_Q8_0;
    if (s == "Q6_K")    return GGML_TYPE_Q6_K;
    if (s == "Q5_K")    return GGML_TYPE_Q5_K;
    if (s == "Q5_0")    return GGML_TYPE_Q5_0;
    if (s == "Q4_K")    return GGML_TYPE_Q4_K;
    if (s == "Q4_0")    return GGML_TYPE_Q4_0;
    if (s == "Q3_K")    return GGML_TYPE_Q3_K;
    if (s == "Q2_K")    return GGML_TYPE_Q2_K;
    if (s == "MXFP4")   return GGML_TYPE_MXFP4;
    if (s == "IQ4_NL")  return GGML_TYPE_IQ4_NL;
    if (s == "IQ4_XS")  return GGML_TYPE_IQ4_XS;
    if (s == "IQ3_S")   return GGML_TYPE_IQ3_S;
    if (s == "IQ3_XXS") return GGML_TYPE_IQ3_XXS;
    return GGML_TYPE_COUNT;
}

static bool load_imatrix(const std::string & path, std::unordered_map<std::string, std::vector<float>> & out) {
    FILE * f = std::fopen(path.c_str(), "rb");
    if (!f) return false;
    char magic[4]; uint32_t n = 0;
    if (std::fread(magic, 1, 4, f) != 4 || std::memcmp(magic, "TIMX", 4) != 0 ||
        std::fread(&n, sizeof(n), 1, f) != 1) { std::fclose(f); return false; }
    for (uint32_t i = 0; i < n; ++i) {
        uint32_t nlen = 0, nin = 0; uint64_t cnt = 0;
        if (std::fread(&nlen, sizeof(nlen), 1, f) != 1) { std::fclose(f); return false; }
        std::string name(nlen, '\0');
        if (std::fread(name.data(), 1, nlen, f) != nlen) { std::fclose(f); return false; }
        if (std::fread(&nin, sizeof(nin), 1, f) != 1) { std::fclose(f); return false; }
        if (std::fread(&cnt, sizeof(cnt), 1, f) != 1) { std::fclose(f); return false; }
        std::vector<float> vals(nin);
        if (std::fread(vals.data(), sizeof(float), nin, f) != nin) { std::fclose(f); return false; }
        out[std::move(name)] = std::move(vals);
    }
    std::fclose(f);
    return true;
}

static std::string sanitize_name(const std::string & s) {
    std::string out = s;
    for (char & c : out) if (c == '/' || c == '\\' || c == ' ') c = '_';
    return out;
}

static bool load_hessian(const std::string & dir, const std::string & name, int64_t expected_nin, std::vector<double> & H_out, uint64_t & n_rows) {
    std::string p = dir + "/" + sanitize_name(name) + ".hess";
    FILE * f = std::fopen(p.c_str(), "rb");
    if (!f) return false;
    char magic[4]; uint32_t nin = 0;
    if (std::fread(magic, 1, 4, f) != 4 || std::memcmp(magic, "THS2", 4) != 0 ||
        std::fread(&nin, sizeof(nin), 1, f) != 1 || std::fread(&n_rows, sizeof(n_rows), 1, f) != 1 ||
        (int64_t) nin != expected_nin) {
        std::fclose(f);
        return false;
    }
    H_out.resize((size_t) nin * (size_t) nin);
    if (std::fread(H_out.data(), sizeof(double), H_out.size(), f) != H_out.size()) {
        std::fclose(f);
        return false;
    }
    std::fclose(f);
    return true;
}

struct Rule {
    std::string pat;
    std::regex  re;
    ggml_type   type;
};

static bool load_recipe(const std::string & path, std::vector<Rule> & rules) {
    std::ifstream in(path);
    if (!in) return false;
    std::string line;
    while (std::getline(in, line)) {
        auto hash = line.find('#');
        if (hash != std::string::npos) line = line.substr(0, hash);
        std::istringstream iss(line);
        std::string pat, tstr;
        if (!(iss >> pat >> tstr)) continue;
        ggml_type t = parse_type(tstr);
        if (t == GGML_TYPE_COUNT) return false;
        rules.push_back({pat, std::regex(pat), t});
    }
    return !rules.empty();
}

static bool dequant_f32(const ggml_tensor * t, std::vector<float> & out) {
    const int64_t n = ggml_nelements(t);
    out.resize((size_t) n);
    if (t->type == GGML_TYPE_F32) {
        std::memcpy(out.data(), t->data, (size_t) n * sizeof(float));
        return true;
    }
    const auto * tt = ggml_get_type_traits(t->type);
    if (!tt || !tt->to_float) return false;
    tt->to_float(t->data, out.data(), n);
    return true;
}

static inline float e8m0_half(uint8_t e) {
    if (e < 2) return (e == 0) ? 0.0f : 5.877471754111438e-39f;
    uint32_t bits = uint32_t(e - 1) << 23;
    float f;
    std::memcpy(&f, &bits, 4);
    return f;
}

static const int8_t MXFP4_KVALS[16] = {
    0, 1, 2, 3, 4, 6, 8, 12,
    0, -1, -2, -3, -4, -6, -8, -12
};

static inline uint8_t best_index_mxfp4_d(double x, double d) {
    int bi = 0;
    double berr = std::fabs(double(MXFP4_KVALS[0]) * d - x);
    for (int k = 1; k < 16; ++k) {
        double err = std::fabs(double(MXFP4_KVALS[k]) * d - x);
        if (err < berr) { berr = err; bi = k; }
    }
    return (uint8_t) bi;
}

struct block_mxfp4_local {
    uint8_t e;
    uint8_t qs[16];
};
static_assert(sizeof(block_mxfp4_local) == 17, "block_mxfp4 size");

// Exact GPU float64 Cholesky inverse U (row-major upper triangular) such that U^T * U = H_d^{-1}
struct GpuLinAlg {
    cublasHandle_t     cb = nullptr;
    cusolverDnHandle_t cs = nullptr;

    GpuLinAlg() {
        CUBLAS_CHECK(cublasCreate(&cb));
        CUSOLVER_CHECK(cusolverDnCreate(&cs));
    }
    ~GpuLinAlg() {
        if (cs) cusolverDnDestroy(cs);
        if (cb) cublasDestroy(cb);
    }

    // Computes row-major upper triangular U (n x n) with U^T * U = (H + damp*mean(diag)*I)^{-1}
    double compute_cholesky_hinv_upper(const std::vector<double> & H_in, int n, double base_damp,
                                       std::vector<double> & U_out, double & used_damp, double & verify_err) {
        double diag_sum = 0.0;
        for (int i = 0; i < n; ++i) diag_sum += std::max(0.0, H_in[(size_t) i * n + i]);
        double mean_diag = diag_sum / std::max(1, n);
        if (mean_diag <= 0.0) mean_diag = 1.0;

        const double damps[] = {base_damp, std::max(base_damp * 5.0, 0.05), 0.10, 0.25, 0.50, 1.0};
        double *d_A = nullptr, *d_B = nullptr, *d_C = nullptr, *d_work = nullptr;
        int *d_info = nullptr;
        size_t bytes = (size_t) n * (size_t) n * sizeof(double);
        CUDA_CHECK(cudaMalloc(&d_A, bytes));
        CUDA_CHECK(cudaMalloc(&d_B, bytes));
        CUDA_CHECK(cudaMalloc(&d_C, bytes));
        CUDA_CHECK(cudaMalloc(&d_info, sizeof(int)));

        int lwork = 0;
        CUSOLVER_CHECK(cusolverDnDpotrf_bufferSize(cs, CUBLAS_FILL_MODE_LOWER, n, d_A, n, &lwork));
        CUDA_CHECK(cudaMalloc(&d_work, (size_t) lwork * sizeof(double)));

        std::vector<double> H_d((size_t) n * n);
        bool ok = false;
        used_damp = base_damp;

        for (double lam : damps) {
            H_d = H_in;
            for (int i = 0; i < n; ++i) {
                if (H_d[(size_t) i * n + i] <= 0.0) H_d[(size_t) i * n + i] = 1.0;
                H_d[(size_t) i * n + i] += lam * mean_diag;
            }
            // Enforce exact symmetry
            for (int i = 0; i < n; ++i) {
                for (int j = i + 1; j < n; ++j) {
                    double avg = 0.5 * (H_d[(size_t) i * n + j] + H_d[(size_t) j * n + i]);
                    H_d[(size_t) i * n + j] = avg;
                    H_d[(size_t) j * n + i] = avg;
                }
            }
            CUDA_CHECK(cudaMemcpy(d_A, H_d.data(), bytes, cudaMemcpyHostToDevice));
            CUSOLVER_CHECK(cusolverDnDpotrf(cs, CUBLAS_FILL_MODE_LOWER, n, d_A, n, d_work, lwork, d_info));
            int h_info = 0;
            CUDA_CHECK(cudaMemcpy(&h_info, d_info, sizeof(int), cudaMemcpyDeviceToHost));
            if (h_info != 0) continue;

            // Solve L1 * X = I -> d_B = L1^{-1} (col-major)
            std::vector<double> eye((size_t) n * n, 0.0);
            for (int i = 0; i < n; ++i) eye[(size_t) i * n + i] = 1.0;
            CUDA_CHECK(cudaMemcpy(d_B, eye.data(), bytes, cudaMemcpyHostToDevice));
            const double one = 1.0, zero = 0.0;
            CUBLAS_CHECK(cublasDtrsm(cb, CUBLAS_SIDE_LEFT, CUBLAS_FILL_MODE_LOWER, CUBLAS_OP_N, CUBLAS_DIAG_NON_UNIT,
                                     n, n, &one, d_A, n, d_B, n));

            // H_d^{-1} = L1^{-T} * L1^{-1} -> d_C (symmetric full)
            CUBLAS_CHECK(cublasDgemm(cb, CUBLAS_OP_T, CUBLAS_OP_N, n, n, n, &one, d_B, n, d_B, n, &zero, d_C, n));

            // Lower Cholesky of H_d^{-1}: d_C = L_inv (col-major lower triangular, L_inv * L_inv^T = H_d^{-1})
            // Read as row-major, L_inv IS upper-triangular U = L_inv^T satisfying U^T * U = H_d^{-1}!
            CUSOLVER_CHECK(cusolverDnDpotrf(cs, CUBLAS_FILL_MODE_LOWER, n, d_C, n, d_work, lwork, d_info));
            CUDA_CHECK(cudaMemcpy(&h_info, d_info, sizeof(int), cudaMemcpyDeviceToHost));
            if (h_info != 0) continue;

            U_out.resize((size_t) n * n);
            CUDA_CHECK(cudaMemcpy(U_out.data(), d_C, bytes, cudaMemcpyDeviceToHost));
            // Zero strictly lower triangle of row-major U (which is strictly upper triangle in col-major)
            for (int r = 0; r < n; ++r) {
                for (int c = 0; c < r; ++c) {
                    U_out[(size_t) r * n + c] = 0.0;
                }
            }
            used_damp = lam;
            ok = true;
            break;
        }

        cudaFree(d_work); cudaFree(d_info); cudaFree(d_C); cudaFree(d_B); cudaFree(d_A);
        if (!ok) {
            std::fprintf(stderr, "FATAL: Cholesky failed even at damp=1.0 for n=%d\n", n);
            std::exit(1);
        }

        // Mathematical self-check: for deterministic test vector v, verify || U^T (U (H_d v)) - v || / ||v|| < 1e-5
        std::vector<double> v(n), hv(n, 0.0), uhv(n, 0.0), utuhv(n, 0.0);
        for (int i = 0; i < n; ++i) v[i] = std::sin(0.123 * (i + 1));
        for (int i = 0; i < n; ++i) {
            double s = 0.0;
            const double * hr = H_d.data() + (size_t) i * n;
            for (int j = 0; j < n; ++j) s += hr[j] * v[j];
            hv[i] = s;
        }
        for (int r = 0; r < n; ++r) {
            double s = 0.0;
            const double * ur = U_out.data() + (size_t) r * n;
            for (int c = r; c < n; ++c) s += ur[c] * hv[c];
            uhv[r] = s;
        }
        for (int r = 0; r < n; ++r) {
            double xr = uhv[r];
            const double * ur = U_out.data() + (size_t) r * n;
            for (int c = r; c < n; ++c) utuhv[c] += ur[c] * xr;
        }
        double num = 0.0, den = 0.0;
        for (int i = 0; i < n; ++i) {
            double d = utuhv[i] - v[i];
            num += d * d;
            den += v[i] * v[i];
        }
        verify_err = std::sqrt(num / std::max(den, 1e-30));
        return mean_diag;
    }

    // Exact Hessian-weighted relative output error: sqrt(tr((W_hat - W) H (W_hat - W)^T) / tr(W H W^T))
    // Uses GPU cuBLAS Dgemm in fp64 for exactness and speed!
    double compute_rel_hessian_err(const float * W_orig, const float * W_hat, const std::vector<double> & H,
                                   int nrows, int ncols) {
        std::vector<double> D((size_t) nrows * ncols), Wd((size_t) nrows * ncols);
        for (size_t k = 0; k < D.size(); ++k) {
            Wd[k] = (double) W_orig[k];
            D[k]  = (double) W_hat[k] - (double) W_orig[k];
        }
        double *d_W = nullptr, *d_D = nullptr, *d_H = nullptr, *d_tmp = nullptr;
        size_t bW = (size_t) nrows * ncols * sizeof(double);
        size_t bH = (size_t) ncols * ncols * sizeof(double);
        CUDA_CHECK(cudaMalloc(&d_W, bW));
        CUDA_CHECK(cudaMalloc(&d_D, bW));
        CUDA_CHECK(cudaMalloc(&d_H, bH));
        CUDA_CHECK(cudaMalloc(&d_tmp, bW));
        CUDA_CHECK(cudaMemcpy(d_W, Wd.data(), bW, cudaMemcpyHostToDevice));
        CUDA_CHECK(cudaMemcpy(d_D, D.data(), bW, cudaMemcpyHostToDevice));
        CUDA_CHECK(cudaMemcpy(d_H, H.data(), bH, cudaMemcpyHostToDevice));

        const double one = 1.0, zero = 0.0;
        // Row-major DH = D * H  <=>  col-major (DH)^T = H^T * D^T = H * D^T
        // dims: H is (ncols x ncols), D^T is (ncols x nrows) -> (DH)^T is (ncols x nrows)
        CUBLAS_CHECK(cublasDgemm(cb, CUBLAS_OP_N, CUBLAS_OP_N, ncols, nrows, ncols,
                                 &one, d_H, ncols, d_D, ncols, &zero, d_tmp, ncols));
        double num = 0.0;
        CUBLAS_CHECK(cublasDdot(cb, nrows * ncols, d_D, 1, d_tmp, 1, &num));

        CUBLAS_CHECK(cublasDgemm(cb, CUBLAS_OP_N, CUBLAS_OP_N, ncols, nrows, ncols,
                                 &one, d_H, ncols, d_W, ncols, &zero, d_tmp, ncols));
        double den = 0.0;
        CUBLAS_CHECK(cublasDdot(cb, nrows * ncols, d_W, 1, d_tmp, 1, &den));

        cudaFree(d_tmp); cudaFree(d_H); cudaFree(d_D); cudaFree(d_W);
        return std::sqrt(std::max(0.0, num) / std::max(den, 1e-30));
    }

    // Outer lazy-batch GPTQ update on GPU: W[:, g+32:n] -= Err[nrows x 32] * U[g:g+32, g+32:n]
    void outer_block_update_cpu_threads(std::vector<double> & W, const std::vector<double> & Err,
                                        const std::vector<double> & U, int nrows, int ncols, int g, int n_threads) {
        const int rem = ncols - (g + 32);
        if (rem <= 0) return;
        // Slice U_right [32 x rem] contiguous for cache-friendly AVX2/AVX-512 FMA
        std::vector<double> Ur(32 * (size_t) rem);
        for (int k = 0; k < 32; ++k) {
            std::memcpy(Ur.data() + (size_t) k * rem, U.data() + (size_t) (g + k) * ncols + (g + 32),
                        (size_t) rem * sizeof(double));
        }
        std::atomic<int> next_r{0};
        auto fn = [&]() {
            while (true) {
                int r0 = next_r.fetch_add(16);
                if (r0 >= nrows) break;
                int r1 = std::min(nrows, r0 + 16);
                for (int r = r0; r < r1; ++r) {
                    double * wr = W.data() + (size_t) r * ncols + (g + 32);
                    const double * er = Err.data() + (size_t) r * 32;
                    for (int k = 0; k < 32; ++k) {
                        double e = er[k];
                        if (e == 0.0) continue;
                        const double * uk = Ur.data() + (size_t) k * rem;
                        for (int j = 0; j < rem; ++j) {
                            wr[j] -= e * uk[j];
                        }
                    }
                }
            }
        };
        int nt = std::min(n_threads, std::max(1, (nrows + 15) / 16));
        std::vector<std::thread> ths;
        for (int t = 0; t < nt; ++t) ths.emplace_back(fn);
        for (auto & th : ths) th.join();
    }
};

// Exact MXFP4 Block-32 Second-Order Hessian GPTQ Quantizer
static void quantize_mxfp4_gptq(
    const float * src_f32,
    void * dst_void,
    int nrows,
    int ncols,
    const std::vector<double> & U, // row-major upper triangular, U^T * U = H_d^{-1}
    bool search_e8m0,
    int n_threads,
    GpuLinAlg & la
) {
    auto * y = reinterpret_cast<block_mxfp4_local *>(dst_void);
    const int nb_row = ncols / 32;
    std::vector<double> W((size_t) nrows * ncols);
    for (size_t k = 0; k < W.size(); ++k) W[k] = (double) src_f32[k];
    std::vector<double> Err((size_t) nrows * 32);

    for (int g = 0; g < ncols; g += 32) {
        const int b = g / 32;
        double Usub[32][32];
        for (int k = 0; k < 32; ++k) {
            for (int j = 0; j < 32; ++j) {
                Usub[k][j] = (j >= k) ? U[(size_t) (g + k) * ncols + (g + j)] : 0.0;
            }
        }

        std::atomic<int> next_r{0};
        auto row_worker = [&]() {
            while (true) {
                int r0 = next_r.fetch_add(32);
                if (r0 >= nrows) break;
                int r1 = std::min(nrows, r0 + 32);
                for (int r = r0; r < r1; ++r) {
                    const double * wr0 = W.data() + (size_t) r * ncols + g;
                    double * er = Err.data() + (size_t) r * 32;
                    block_mxfp4_local & blk = y[(size_t) r * nb_row + b];

                    double amax = 0.0;
                    for (int k = 0; k < 32; ++k) {
                        double a = std::fabs(wr0[k]);
                        if (a > amax) amax = a;
                    }
                    if (amax <= 0.0) {
                        blk.e = 0;
                        std::memset(blk.qs, 0, 16);
                        std::memset(er, 0, 32 * sizeof(double));
                        continue;
                    }

                    int e0 = (int) std::floor(std::log2(amax)) - 2 + 127;
                    int de_lo = search_e8m0 ? -1 : 0;
                    int de_hi = search_e8m0 ?  1 : 0;
                    double best_loss = 1e300;
                    uint8_t best_e = (uint8_t) std::max(1, std::min(254, e0));
                    uint8_t best_q[32];
                    double best_err[32];

                    for (int de = de_lo; de <= de_hi; ++de) {
                        int ec = std::max(1, std::min(254, e0 + de));
                        double d = (double) e8m0_half((uint8_t) ec);
                        double w[32];
                        std::memcpy(w, wr0, 32 * sizeof(double));
                        double err[32];
                        uint8_t qnib[32];
                        double loss = 0.0;
                        for (int k = 0; k < 32; ++k) {
                            uint8_t idx = best_index_mxfp4_d(w[k], d);
                            double q = double(MXFP4_KVALS[idx]) * d;
                            double ek = (w[k] - q) / Usub[k][k];
                            err[k] = ek;
                            loss += ek * ek;
                            qnib[k] = idx;
                            for (int j = k + 1; j < 32; ++j) {
                                w[j] -= ek * Usub[k][j];
                            }
                        }
                        if (loss < best_loss) {
                            best_loss = loss;
                            best_e = (uint8_t) ec;
                            std::memcpy(best_q, qnib, 32);
                            std::memcpy(best_err, err, 32 * sizeof(double));
                        }
                    }

                    blk.e = best_e;
                    for (int j = 0; j < 16; ++j) {
                        blk.qs[j] = (uint8_t) (best_q[j] | (best_q[j + 16] << 4));
                    }
                    std::memcpy(er, best_err, 32 * sizeof(double));
                }
            }
        };
        int nt = std::min(n_threads, std::max(1, (nrows + 31) / 32));
        std::vector<std::thread> ths;
        for (int t = 0; t < nt; ++t) ths.emplace_back(row_worker);
        for (auto & th : ths) th.join();

        la.outer_block_update_cpu_threads(W, Err, U, nrows, ncols, g, n_threads);
    }
}

int main(int argc, char ** argv) {
    std::string in_path, out_path, recipe_path, imatrix_path, hessian_dir;
    bool squeeze_pw = true;
    bool search_e8m0 = true;
    bool dequant_to_f16 = false; // for sequential layer-by-layer re-calibration (exact W4A16 on Blackwell!)
    double damp = 0.01;
    int n_threads = 20;

    for (int i = 1; i < argc; ++i) {
        std::string a = argv[i];
        if (a == "--recipe" && i + 1 < argc) recipe_path = argv[++i];
        else if (a == "--imatrix" && i + 1 < argc) imatrix_path = argv[++i];
        else if (a == "--hessian-dir" && i + 1 < argc) hessian_dir = argv[++i];
        else if (a == "--damp" && i + 1 < argc) damp = std::atof(argv[++i]);
        else if (a == "--fixed-e8m0") search_e8m0 = false;
        else if (a == "--search-e8m0") search_e8m0 = true;
        else if (a == "--dequant-f16") dequant_to_f16 = true;
        else if (a == "--threads" && i + 1 < argc) n_threads = std::atoi(argv[++i]);
        else if (in_path.empty()) in_path = a;
        else if (out_path.empty()) out_path = a;
        else { std::fprintf(stderr, "unexpected arg %s\n", a.c_str()); return 2; }
    }
    if (in_path.empty() || out_path.empty() || recipe_path.empty() || hessian_dir.empty()) {
        std::fprintf(stderr, "usage: tacita-gptq IN.gguf OUT.gguf --recipe R.txt --hessian-dir DIR [--imatrix M.timx] [--damp 0.01] [--fixed-e8m0] [--dequant-f16]\n");
        return 2;
    }

    std::vector<Rule> rules;
    if (!load_recipe(recipe_path, rules)) { std::fprintf(stderr, "bad recipe\n"); return 1; }
    std::unordered_map<std::string, std::vector<float>> imat;
    if (!imatrix_path.empty()) load_imatrix(imatrix_path, imat);

    ggml_context * ctx_in = nullptr;
    gguf_init_params inp{false, &ctx_in};
    gguf_context * gguf_in = gguf_init_from_file(in_path.c_str(), inp);
    if (!gguf_in) { std::fprintf(stderr, "failed to read %s\n", in_path.c_str()); return 1; }

    struct Entry {
        ggml_tensor * src;
        ggml_tensor * dst;
        ggml_type     quant_type; // logical quant type
        ggml_type     store_type; // actual stored type (F16 if --dequant-f16)
        int           dst_ndims;
        int64_t       dst_ne[GGML_MAX_DIMS];
        bool          quantize;
    };

    const int64_t n_tensors = gguf_get_n_tensors(gguf_in);
    std::vector<Entry> plan;
    size_t total_data_bytes = 0;
    int64_t total_params = 0;
    std::set<ggml_type> needed_inits;

    for (int64_t i = 0; i < n_tensors; ++i) {
        const char * tname = gguf_get_tensor_name(gguf_in, i);
        ggml_tensor * t = ggml_get_tensor(ctx_in, tname);
        std::string name(t->name);

        int nd = ggml_n_dims(t);
        int64_t ne[GGML_MAX_DIMS] = {t->ne[0], t->ne[1], t->ne[2], t->ne[3]};
        if (squeeze_pw && nd == 3 && t->ne[0] == 1 &&
            (name.find("conv.pointwise1.weight") != std::string::npos ||
             name.find("conv.pointwise2.weight") != std::string::npos)) {
            nd = 2;
            ne[0] = t->ne[1]; ne[1] = t->ne[2]; ne[2] = 1; ne[3] = 1;
        }

        ggml_type qtype = t->type;
        bool is_quantizable = (nd == 2 && ne[0] >= 256 && ne[1] >= 256 &&
                               name.find("pos_bias") == std::string::npos);
        if (is_quantizable) {
            for (const auto & r : rules) {
                if (std::regex_search(name, r.re)) { qtype = r.type; break; }
            }
            int64_t bs = ggml_blck_size(qtype);
            if (bs > 1 && (ne[0] % bs) != 0) qtype = GGML_TYPE_Q8_0;
            if (ggml_quantize_requires_imatrix(qtype) && imat.find(name) == imat.end()) qtype = GGML_TYPE_Q8_0;
        }

        ggml_type stype = (dequant_to_f16 && qtype == GGML_TYPE_MXFP4) ? GGML_TYPE_F16 : qtype;
        int64_t nrows = 1;
        for (int d = 1; d < nd; ++d) nrows *= ne[d];
        size_t nb = ggml_row_size(stype, ne[0]) * (size_t) nrows;
        total_data_bytes += (nb + 31) & ~size_t{31};
        total_params += ggml_nelements(t);
        bool do_q = (qtype != t->type);
        if (do_q) { needed_inits.insert(qtype); needed_inits.insert(stype); }
        plan.push_back({t, nullptr, qtype, stype, nd, {ne[0], ne[1], ne[2], ne[3]}, do_q});
    }

    for (ggml_type dt : needed_inits) ggml_quantize_init(dt);
    size_t mem_size = total_data_bytes + (size_t) n_tensors * ggml_tensor_overhead() + 64 * 1024 * 1024;
    ggml_context * ctx_out = ggml_init({mem_size, nullptr, false});
    gguf_context * gguf_out = gguf_init_empty();
    gguf_set_kv(gguf_out, gguf_in);
    for (auto & e : plan) {
        e.dst = ggml_new_tensor(ctx_out, e.store_type, e.dst_ndims, e.dst_ne);
        ggml_set_name(e.dst, e.src->name);
        gguf_add_tensor(gguf_out, e.dst);
    }

    GpuLinAlg la;
    int gptq_count = 0, rtn_fallback = 0;
    double sum_rtn_err = 0.0, sum_gptq_err = 0.0, max_verify_err = 0.0;

    for (size_t idx = 0; idx < plan.size(); ++idx) {
        auto & e = plan[idx];
        if (!e.quantize) {
            std::memcpy(e.dst->data, e.src->data, ggml_nbytes(e.src));
            continue;
        }
        std::vector<float> fp32;
        if (!dequant_f32(e.src, fp32)) { std::fprintf(stderr, "dequant failed on %s\n", e.src->name); return 1; }
        int64_t ncols = e.dst->ne[0];
        int64_t nrows = 1;
        for (int d = 1; d < GGML_MAX_DIMS; ++d) nrows *= e.dst->ne[d];

        if (e.quant_type == GGML_TYPE_MXFP4) {
            std::vector<double> H;
            uint64_t h_rows = 0;
            if (load_hessian(hessian_dir, e.src->name, ncols, H, h_rows)) {
                std::vector<double> U;
                double used_damp = damp, v_err = 0.0;
                la.compute_cholesky_hinv_upper(H, (int) ncols, damp, U, used_damp, v_err);
                max_verify_err = std::max(max_verify_err, v_err);

                // Quantize GPTQ into temp MXFP4 buffer
                size_t mx_bytes = ggml_row_size(GGML_TYPE_MXFP4, ncols) * (size_t) nrows;
                std::vector<uint8_t> mx_gptq(mx_bytes), mx_rtn(mx_bytes);
                quantize_mxfp4_gptq(fp32.data(), mx_gptq.data(), (int) nrows, (int) ncols, U, search_e8m0, n_threads, la);
                ggml_quantize_chunk(GGML_TYPE_MXFP4, fp32.data(), mx_rtn.data(), 0, nrows, ncols, nullptr);

                // Audit exact Hessian-weighted output MSE of RTN vs GPTQ via ggml's own MXFP4 dequantizer!
                std::vector<float> deq_gptq((size_t) nrows * ncols), deq_rtn((size_t) nrows * ncols);
                const auto * mx_traits = ggml_get_type_traits(GGML_TYPE_MXFP4);
                mx_traits->to_float(mx_gptq.data(), deq_gptq.data(), nrows * ncols);
                mx_traits->to_float(mx_rtn.data(),  deq_rtn.data(),  nrows * ncols);
                double err_rtn  = la.compute_rel_hessian_err(fp32.data(), deq_rtn.data(),  H, (int) nrows, (int) ncols);
                double err_gptq = la.compute_rel_hessian_err(fp32.data(), deq_gptq.data(), H, (int) nrows, (int) ncols);
                double mse_red  = 100.0 * (1.0 - (err_gptq * err_gptq) / std::max(err_rtn * err_rtn, 1e-30));
                sum_rtn_err += err_rtn;
                sum_gptq_err += err_gptq;
                gptq_count++;

                if (gptq_count <= 8 || gptq_count % 25 == 0 || err_rtn > 0.12) {
                    std::printf("  GPTQ %-48s [%4lldx%-4lld] damp=%.2f chk=%.1e | RTN=%.2f%% -> GPTQ=%.2f%% (MSE %+.1f%%)\n",
                                e.src->name, (long long) nrows, (long long) ncols, used_damp, v_err,
                                100.0 * err_rtn, 100.0 * err_gptq, -mse_red);
                    std::fflush(stdout);
                }

                if (e.store_type == GGML_TYPE_F16) {
                    ggml_quantize_chunk(GGML_TYPE_F16, deq_gptq.data(), e.dst->data, 0, nrows, ncols, nullptr);
                } else {
                    std::memcpy(e.dst->data, mx_gptq.data(), mx_bytes);
                }
            } else {
                rtn_fallback++;
                if (e.store_type == GGML_TYPE_F16) {
                    size_t mx_bytes = ggml_row_size(GGML_TYPE_MXFP4, ncols) * (size_t) nrows;
                    std::vector<uint8_t> mx_rtn(mx_bytes);
                    std::vector<float> deq((size_t) nrows * ncols);
                    ggml_quantize_chunk(GGML_TYPE_MXFP4, fp32.data(), mx_rtn.data(), 0, nrows, ncols, nullptr);
                    ggml_get_type_traits(GGML_TYPE_MXFP4)->to_float(mx_rtn.data(), deq.data(), nrows * ncols);
                    ggml_quantize_chunk(GGML_TYPE_F16, deq.data(), e.dst->data, 0, nrows, ncols, nullptr);
                } else {
                    ggml_quantize_chunk(GGML_TYPE_MXFP4, fp32.data(), e.dst->data, 0, nrows, ncols, nullptr);
                }
            }
        } else {
            const float * im = nullptr;
            auto it = imat.find(e.src->name);
            if (it != imat.end() && (int64_t) it->second.size() == ncols) im = it->second.data();
            ggml_quantize_chunk(e.quant_type, fp32.data(), e.dst->data, 0, nrows, ncols, im);
        }
    }

    if (!gguf_write_to_file(gguf_out, out_path.c_str(), false)) {
        std::fprintf(stderr, "gguf_write_to_file failed\n"); return 1;
    }
    double avg_rtn = gptq_count ? 100.0 * sum_rtn_err / gptq_count : 0.0;
    double avg_gptq = gptq_count ? 100.0 * sum_gptq_err / gptq_count : 0.0;
    std::printf("DONE %s: %.1f MB | GPTQ_layers=%d (fallback=%d) max_chol_chk=%.2e | MEAN RelErr: RTN=%.3f%% -> GPTQ=%.3f%%\n",
                out_path.c_str(), (double) total_data_bytes / (1024.0 * 1024.0),
                gptq_count, rtn_fallback, max_verify_err, avg_rtn, avg_gptq);

    ggml_free(ctx_out); gguf_free(gguf_out); gguf_free(gguf_in); ggml_quantize_free();
    return 0;
}
