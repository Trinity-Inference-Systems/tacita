#pragma once
#include "ggml-backend.h"
#include "ggml.h"
#include <cmath>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <dlfcn.h>
#include <mutex>
#include <string>
#include <sys/stat.h>
#include <unordered_map>
#include <vector>

namespace tacita_imatrix {

struct Entry {
    std::vector<double> sum_sq;
    uint64_t            n_rows = 0;
};

struct HessEntry {
    int64_t             n_in   = 0;
    uint64_t            n_rows = 0;
    std::vector<double> H; // n_in * n_in symmetric, accumulated in fp64
};

// Dynamic CUDA + cuBLAS handle (zero CMake changes; libcublas/libcudart already loaded in process!)
struct CudaSyrk {
    using cudaMalloc_t   = int (*)(void **, size_t);
    using cudaFree_t     = int (*)(void *);
    using cudaMemcpy_t   = int (*)(void *, const void *, size_t, int);
    using cublasCreate_t = int (*)(void **);
    using cublasSgemm_t  = int (*)(void *, int, int, int, int, int,
                                   const float *, const float *, int,
                                   const float *, int,
                                   const float *, float *, int);

    bool           inited   = false;
    bool           avail    = false;
    void *         handle   = nullptr;
    cudaMalloc_t   pMalloc  = nullptr;
    cudaFree_t     pFree    = nullptr;
    cudaMemcpy_t   pMemcpy  = nullptr;
    cublasCreate_t pCreate  = nullptr;
    cublasSgemm_t  pSgemm   = nullptr;
    float *        d_A      = nullptr;
    size_t         d_A_cap  = 0;
    float *        d_C      = nullptr;
    size_t         d_C_cap  = 0;
    std::vector<float> h_C;

    void init() {
        if (inited) return;
        inited = true;
        void * self = dlopen(nullptr, RTLD_LAZY);
        void * rt   = dlopen("libcudart.so.13", RTLD_LAZY | RTLD_NOLOAD);
        if (!rt) rt = dlopen("libcudart.so", RTLD_LAZY);
        void * cb   = dlopen("libcublas.so.13", RTLD_LAZY | RTLD_NOLOAD);
        if (!cb) cb = dlopen("libcublas.so", RTLD_LAZY);
        auto sym = [&](const char * name) -> void * {
            void * p = self ? dlsym(self, name) : nullptr;
            if (!p && rt) p = dlsym(rt, name);
            if (!p && cb) p = dlsym(cb, name);
            return p;
        };
        pMalloc = (cudaMalloc_t)   sym("cudaMalloc");
        pFree   = (cudaFree_t)     sym("cudaFree");
        pMemcpy = (cudaMemcpy_t)   sym("cudaMemcpy");
        pCreate = (cublasCreate_t) sym("cublasCreate_v2");
        pSgemm  = (cublasSgemm_t)  sym("cublasSgemm_v2");
        if (pMalloc && pFree && pMemcpy && pCreate && pSgemm && pCreate(&handle) == 0) {
            avail = true;
            std::fprintf(stderr, "tacita_hessian: GPU cuBLAS Sgemm accelerator active\n");
        } else {
            std::fprintf(stderr, "tacita_hessian: falling back to CPU outer product\n");
        }
    }

    // Computes H_batch = X^T X where X is row-major [n_rows x n_in], adds into dst_H (fp64)
    void accum_xtx(const float * h_X, int n_rows, int n_in, std::vector<double> & dst_H) {
        init();
        const size_t n_in2 = (size_t) n_in * (size_t) n_in;
        if (avail) {
            const size_t bytes_A = (size_t) n_rows * (size_t) n_in * sizeof(float);
            const size_t bytes_C = n_in2 * sizeof(float);
            if (bytes_A > d_A_cap) {
                if (d_A) pFree(d_A);
                d_A = nullptr; d_A_cap = 0;
                if (pMalloc((void **) &d_A, bytes_A) == 0) d_A_cap = bytes_A;
            }
            if (bytes_C > d_C_cap) {
                if (d_C) pFree(d_C);
                d_C = nullptr; d_C_cap = 0;
                if (pMalloc((void **) &d_C, bytes_C) == 0) d_C_cap = bytes_C;
            }
            if (d_A && d_C) {
                // cudaMemcpyHostToDevice = 1, cudaMemcpyDeviceToHost = 2
                // CUBLAS_OP_N = 0, CUBLAS_OP_T = 1
                // In col-major view, X is A[n_in x n_rows] (lda = n_in); C = A * A^T = X^T * X
                pMemcpy(d_A, h_X, bytes_A, 1);
                const float alpha = 1.0f, beta = 0.0f;
                int st = pSgemm(handle, 0, 1, n_in, n_in, n_rows,
                                &alpha, d_A, n_in, d_A, n_in, &beta, d_C, n_in);
                if (st == 0) {
                    h_C.resize(n_in2);
                    pMemcpy(h_C.data(), d_C, bytes_C, 2);
                    for (size_t k = 0; k < n_in2; ++k) {
                        dst_H[k] += (double) h_C[k];
                    }
                    return;
                }
            }
        }
        // CPU fallback
        for (int r = 0; r < n_rows; ++r) {
            const float * row = h_X + (size_t) r * (size_t) n_in;
            for (int i = 0; i < n_in; ++i) {
                double vi = (double) row[i];
                double * hi = dst_H.data() + (size_t) i * (size_t) n_in;
                for (int j = 0; j < n_in; ++j) {
                    hi[j] += vi * (double) row[j];
                }
            }
        }
    }
};

struct State {
    std::mutex                                 mu;
    std::string                                out_path;
    std::string                                hess_dir;
    std::string                                hess_filter;
    uint64_t                                   hess_flush_at = 0;
    uint64_t                                   utts_seen     = 0;
    std::unordered_map<std::string, Entry>     data;
    std::unordered_map<std::string, HessEntry> hess;
    std::vector<float>                         tmp;
    CudaSyrk                                   cuda_syrk;

    static State & instance() {
        static State s;
        return s;
    }

    static std::string sanitize_name(const std::string & s) {
        std::string out = s;
        for (char & c : out) {
            if (c == '/' || c == '\\' || c == ' ') c = '_';
        }
        return out;
    }

    void save_imatrix() {
        if (out_path.empty() || data.empty()) return;
        std::string tmp_path = out_path + ".tmp";
        FILE * f = std::fopen(tmp_path.c_str(), "wb");
        if (!f) return;
        const char magic[4] = {'T', 'I', 'M', 'X'};
        uint32_t n = (uint32_t) data.size();
        std::fwrite(magic, 1, 4, f);
        std::fwrite(&n, sizeof(n), 1, f);
        for (const auto & kv : data) {
            uint32_t nlen = (uint32_t) kv.first.size();
            uint32_t nin  = (uint32_t) kv.second.sum_sq.size();
            uint64_t cnt  = kv.second.n_rows;
            std::fwrite(&nlen, sizeof(nlen), 1, f);
            std::fwrite(kv.first.data(), 1, nlen, f);
            std::fwrite(&nin, sizeof(nin), 1, f);
            std::fwrite(&cnt, sizeof(cnt), 1, f);
            std::vector<float> vals(nin);
            double denom = cnt > 0 ? (double) cnt : 1.0;
            for (uint32_t j = 0; j < nin; ++j) {
                vals[j] = (float) (kv.second.sum_sq[j] / denom);
            }
            std::fwrite(vals.data(), sizeof(float), nin, f);
        }
        std::fclose(f);
        std::rename(tmp_path.c_str(), out_path.c_str());
    }

    void save_hessians() {
        if (hess_dir.empty() || hess.empty()) return;
        mkdir(hess_dir.c_str(), 0755);
        std::fprintf(stderr, "tacita_hessian: saving %zu full fp64 Hessians to %s (utts=%llu)...\n",
                     hess.size(), hess_dir.c_str(), (unsigned long long) utts_seen);
        for (const auto & kv : hess) {
            const std::string p = hess_dir + "/" + sanitize_name(kv.first) + ".hess";
            const std::string tp = p + ".tmp";
            FILE * f = std::fopen(tp.c_str(), "wb");
            if (!f) continue;
            const char magic[4] = {'T', 'H', 'S', '2'};
            uint32_t nin = (uint32_t) kv.second.n_in;
            uint64_t cnt = kv.second.n_rows;
            std::fwrite(magic, 1, 4, f);
            std::fwrite(&nin, sizeof(nin), 1, f);
            std::fwrite(&cnt, sizeof(cnt), 1, f);
            double inv = cnt > 0 ? (1.0 / (double) cnt) : 1.0;
            std::vector<double> norm_H(kv.second.H.size());
            for (size_t k = 0; k < norm_H.size(); ++k) {
                norm_H[k] = kv.second.H[k] * inv;
            }
            std::fwrite(norm_H.data(), sizeof(double), norm_H.size(), f);
            std::fclose(f);
            std::rename(tp.c_str(), p.c_str());
        }
        std::fprintf(stderr, "tacita_hessian: saved %zu files cleanly!\n", hess.size());
    }
};

static const ggml_tensor * root_weight(const ggml_tensor * t) {
    while (t != nullptr && t->view_src != nullptr) {
        t = t->view_src;
    }
    return t;
}

static bool eval_cb(ggml_tensor * t, bool ask, void * /*ud*/) {
    if (t == nullptr || t->op != GGML_OP_MUL_MAT) return !ask;
    const ggml_tensor * w = root_weight(t->src[0]);
    const ggml_tensor * x = t->src[1];
    if (w == nullptr || x == nullptr || x->type != GGML_TYPE_F32) return !ask;
    bool is_target = (std::strncmp(w->name, "enc.", 4) == 0 ||
                      std::strncmp(w->name, "pred.", 5) == 0 ||
                      std::strncmp(w->name, "joint.", 6) == 0);
    if (!is_target) return !ask;

    auto & st = State::instance();
    if (!st.hess_dir.empty() && !st.hess_filter.empty()) {
        if (std::strstr(w->name, st.hess_filter.c_str()) == nullptr) return !ask;
    }
    if (ask) return true;

    const int64_t n_in = x->ne[0];
    if (n_in <= 0 || n_in != t->src[0]->ne[0]) return true;
    const size_t nelem = (size_t) ggml_nelements(x);
    if (nelem == 0 || (nelem % (size_t) n_in) != 0) return true;
    const size_t n_rows = nelem / (size_t) n_in;

    std::lock_guard<std::mutex> lk(st.mu);
    st.tmp.resize(nelem);
    ggml_backend_tensor_get(x, st.tmp.data(), 0, nelem * sizeof(float));

    if (!st.out_path.empty()) {
        auto & ent = st.data[std::string(w->name)];
        if (ent.sum_sq.empty()) ent.sum_sq.assign((size_t) n_in, 0.0);
        if (ent.sum_sq.size() == (size_t) n_in) {
            for (size_t r = 0; r < n_rows; ++r) {
                const float * row = st.tmp.data() + r * (size_t) n_in;
                for (int64_t j = 0; j < n_in; ++j) {
                    double v = (double) row[j];
                    ent.sum_sq[(size_t) j] += v * v;
                }
            }
            ent.n_rows += (uint64_t) n_rows;
        }
    }

    if (!st.hess_dir.empty()) {
        auto & he = st.hess[std::string(w->name)];
        if (he.H.empty()) {
            he.n_in = n_in;
            he.H.assign((size_t) n_in * (size_t) n_in, 0.0);
        }
        if (he.n_in == n_in) {
            st.cuda_syrk.accum_xtx(st.tmp.data(), (int) n_rows, (int) n_in, he.H);
            he.n_rows += (uint64_t) n_rows;
        }
    }
    return true;
}

static inline void attach_if_enabled(ggml_backend_sched_t sched) {
    const char * im_env = std::getenv("TACITA_IMATRIX_OUT");
    const char * hd_env = std::getenv("TACITA_HESSIAN_DIR");
    bool do_im = (im_env != nullptr && im_env[0] != '\0');
    bool do_hd = (hd_env != nullptr && hd_env[0] != '\0');
    if (!do_im && !do_hd) return;
    auto & st = State::instance();
    {
        std::lock_guard<std::mutex> lk(st.mu);
        if (do_im) st.out_path = im_env;
        if (do_hd) {
            st.hess_dir = hd_env;
            const char * flt = std::getenv("TACITA_HESSIAN_FILTER");
            st.hess_filter = flt ? std::string(flt) : std::string();
            const char * fa = std::getenv("TACITA_HESSIAN_FLUSH_AT");
            st.hess_flush_at = fa ? (uint64_t) std::strtoull(fa, nullptr, 10) : 0;
        }
    }
    ggml_backend_sched_set_eval_callback(sched, eval_cb, nullptr);
}

static inline void flush_if_enabled() {
    const char * im_env = std::getenv("TACITA_IMATRIX_OUT");
    const char * hd_env = std::getenv("TACITA_HESSIAN_DIR");
    bool do_im = (im_env != nullptr && im_env[0] != '\0');
    bool do_hd = (hd_env != nullptr && hd_env[0] != '\0');
    if (!do_im && !do_hd) return;
    auto & st = State::instance();
    std::lock_guard<std::mutex> lk(st.mu);
    st.utts_seen += 1;
    if (do_im) st.save_imatrix();
    if (do_hd) {
        if (st.hess_flush_at == 0 || st.utts_seen == st.hess_flush_at) {
            st.save_hessians();
        } else if (st.utts_seen % 50 == 0) {
            std::fprintf(stderr, "tacita_hessian: progress %llu/%llu utts (%zu matrices)...\n",
                         (unsigned long long) st.utts_seen, (unsigned long long) st.hess_flush_at, st.hess.size());
        }
    }
}

}  // namespace tacita_imatrix
