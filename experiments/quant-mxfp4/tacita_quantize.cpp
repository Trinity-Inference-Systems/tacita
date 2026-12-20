#include <cmath>
#include "ggml.h"
#include "gguf.h"

#include <atomic>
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

static ggml_type parse_type(const std::string & s) {
    if (s == "F32")     return GGML_TYPE_F32;
    if (s == "F16")     return GGML_TYPE_F16;
    if (s == "BF16")    return GGML_TYPE_BF16;
    if (s == "Q8_0")    return GGML_TYPE_Q8_0;
    if (s == "Q6_K")    return GGML_TYPE_Q6_K;
    if (s == "Q5_K")    return GGML_TYPE_Q5_K;
    if (s == "Q5_0")    return GGML_TYPE_Q5_0;
    if (s == "Q5_1")    return GGML_TYPE_Q5_1;
    if (s == "Q4_K")    return GGML_TYPE_Q4_K;
    if (s == "Q4_0")    return GGML_TYPE_Q4_0;
    if (s == "Q4_1")    return GGML_TYPE_Q4_1;
    if (s == "Q3_K")    return GGML_TYPE_Q3_K;
    if (s == "Q2_K")    return GGML_TYPE_Q2_K;
    if (s == "MXFP4")   return GGML_TYPE_MXFP4;
    if (s == "IQ4_NL")  return GGML_TYPE_IQ4_NL;
    if (s == "IQ4_XS")  return GGML_TYPE_IQ4_XS;
    if (s == "IQ3_S")   return GGML_TYPE_IQ3_S;
    if (s == "IQ3_XXS") return GGML_TYPE_IQ3_XXS;
    if (s == "IQ2_S")   return GGML_TYPE_IQ2_S;
    if (s == "IQ2_XS")  return GGML_TYPE_IQ2_XS;
    if (s == "IQ2_XXS") return GGML_TYPE_IQ2_XXS;
    return GGML_TYPE_COUNT;
}

static bool load_imatrix(const std::string & path, std::unordered_map<std::string, std::vector<float>> & out) {
    FILE * f = std::fopen(path.c_str(), "rb");
    if (!f) return false;
    char magic[4];
    uint32_t n = 0;
    if (std::fread(magic, 1, 4, f) != 4 || std::memcmp(magic, "TIMX", 4) != 0 ||
        std::fread(&n, sizeof(n), 1, f) != 1) {
        std::fclose(f);
        return false;
    }
    for (uint32_t i = 0; i < n; ++i) {
        uint32_t nlen = 0, nin = 0;
        uint64_t cnt = 0;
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
        if (t == GGML_TYPE_COUNT) {
            std::fprintf(stderr, "tacita-quantize: unknown type %s in recipe\n", tstr.c_str());
            return false;
        }
        rules.push_back({pat, std::regex(pat), t});
    }
    return !rules.empty();
}


static void quantize_mxfp4_opt_imatrix(const float * src, void * dst_void, int64_t nrows, int64_t n_per_row, const float * imatrix) {
    static const int8_t kvals[16] = {0, 1, 2, 3, 4, 6, 8, 12, 0, -1, -2, -3, -4, -6, -8, -12};
    struct block_mxfp4_local { uint8_t e; uint8_t qs[16]; };
    static_assert(sizeof(block_mxfp4_local) == 17, "block_mxfp4 size");
    auto * y = reinterpret_cast<block_mxfp4_local *>(dst_void);
    const int64_t nb_row = n_per_row / 32;
    auto e8m0_half = [](uint8_t e) -> float {
        if (e < 2) return (e == 0) ? 0.0f : 5.877471754111438e-39f;
        uint32_t bits = uint32_t(e - 1) << 23;
        float f;
        std::memcpy(&f, &bits, 4);
        return f;
    };
    for (int64_t r = 0; r < nrows; ++r) {
        const float * xrow = src + r * n_per_row;
        for (int64_t b = 0; b < nb_row; ++b) {
            const float * xb = xrow + b * 32;
            const float * wb = imatrix ? (imatrix + b * 32) : nullptr;
            float amax = 0.0f;
            for (int j = 0; j < 32; ++j) {
                float a = std::fabs(xb[j]);
                if (a > amax) amax = a;
            }
            block_mxfp4_local & blk = y[r * nb_row + b];
            if (amax <= 0.0f) {
                blk.e = 0;
                std::memset(blk.qs, 0, 16);
                continue;
            }
            int e0 = (int)std::floor(std::log2(amax)) - 2 + 127;
            uint8_t best_e = (uint8_t)std::max(1, std::min(254, e0));
            double best_loss = 1e300;
            uint8_t best_idx[32];
            uint8_t cur_idx[32];
            for (int de = -1; de <= 1; ++de) {
                int ec = std::max(1, std::min(254, e0 + de));
                float d = e8m0_half((uint8_t)ec);
                double loss = 0.0;
                for (int j = 0; j < 32; ++j) {
                    float v = xb[j];
                    int bi = 0;
                    float berr = std::fabs(kvals[0] * d - v);
                    for (int k = 1; k < 16; ++k) {
                        float err = std::fabs(kvals[k] * d - v);
                        if (err < berr) { berr = err; bi = k; }
                    }
                    cur_idx[j] = (uint8_t)bi;
                    double diff = double(kvals[bi] * d) - double(v);
                    double w = wb ? (double(wb[j]) + 1e-8) : 1.0;
                    loss += w * diff * diff;
                }
                if (loss < best_loss) {
                    best_loss = loss;
                    best_e = (uint8_t)ec;
                    std::memcpy(best_idx, cur_idx, 32);
                }
            }
            blk.e = best_e;
            for (int j = 0; j < 16; ++j) {
                blk.qs[j] = (uint8_t)(best_idx[j] | (best_idx[j + 16] << 4));
            }
        }
    }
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

int main(int argc, char ** argv) {
    std::string in_path, out_path, recipe_path, imatrix_path;
    bool squeeze_pw = true;
    bool mxfp4_opt = false;
    int  n_threads  = 16;

    for (int i = 1; i < argc; ++i) {
        std::string a = argv[i];
        if (a == "--recipe" && i + 1 < argc) recipe_path = argv[++i];
        else if (a == "--imatrix" && i + 1 < argc) imatrix_path = argv[++i];
        else if (a == "--no-squeeze-pw") squeeze_pw = false;
        else if (a == "--squeeze-pw") squeeze_pw = true;
        else if (a == "--mxfp4-opt") mxfp4_opt = true;
        else if (a == "--threads" && i + 1 < argc) n_threads = std::atoi(argv[++i]);
        else if (in_path.empty()) in_path = a;
        else if (out_path.empty()) out_path = a;
        else { std::fprintf(stderr, "unexpected arg %s\n", a.c_str()); return 2; }
    }
    if (in_path.empty() || out_path.empty() || recipe_path.empty()) {
        std::fprintf(stderr, "usage: tacita-quantize IN.gguf OUT.gguf --recipe R.txt [--imatrix M.timx] [--threads 16]\n");
        return 2;
    }

    std::vector<Rule> rules;
    if (!load_recipe(recipe_path, rules)) {
        std::fprintf(stderr, "failed to load recipe %s\n", recipe_path.c_str());
        return 1;
    }
    std::unordered_map<std::string, std::vector<float>> imat;
    if (!imatrix_path.empty()) {
        if (!load_imatrix(imatrix_path, imat)) {
            std::fprintf(stderr, "failed to load imatrix %s\n", imatrix_path.c_str());
            return 1;
        }
        std::printf("loaded imatrix: %zu tensors from %s\n", imat.size(), imatrix_path.c_str());
    }

    ggml_context * ctx_in = nullptr;
    gguf_init_params inp{false, &ctx_in};
    gguf_context * gguf_in = gguf_init_from_file(in_path.c_str(), inp);
    if (!gguf_in) {
        std::fprintf(stderr, "failed to read %s\n", in_path.c_str());
        return 1;
    }

    struct Entry {
        ggml_tensor * src;
        ggml_tensor * dst;
        ggml_type     dst_type;
        int           dst_ndims;
        int64_t       dst_ne[GGML_MAX_DIMS];
        bool          quantize;
    };

    const int64_t n_tensors = gguf_get_n_tensors(gguf_in);
    std::vector<Entry> plan;
    plan.reserve((size_t) n_tensors);
    size_t total_data_bytes = 0;
    int64_t total_params = 0;
    std::map<ggml_type, std::pair<int, size_t>> stats;
    std::set<ggml_type> needed_inits;
    int squeezed = 0;

    for (int64_t i = 0; i < n_tensors; ++i) {
        const char * tname = gguf_get_tensor_name(gguf_in, i);
        ggml_tensor * t = ggml_get_tensor(ctx_in, tname);
        std::string name(t->name);

        int nd = ggml_n_dims(t);
        int64_t ne[GGML_MAX_DIMS];
        for (int d = 0; d < GGML_MAX_DIMS; ++d) ne[d] = t->ne[d];

        if (squeeze_pw && nd == 3 && ne[0] == 1 &&
            name.find("enc.blocks.") != std::string::npos &&
            (name.rfind(".conv.pointwise1.weight") == name.size() - 23 ||
             name.rfind(".conv.pointwise2.weight") == name.size() - 23)) {
            nd = 2;
            ne[0] = t->ne[1];
            ne[1] = t->ne[2];
            ne[2] = 1;
            ne[3] = 1;
            ++squeezed;
        }

        // Only quantize 2D linear/weight matrices (skip 1D biases/norms, 3D/4D convs, small pos_bias)
        ggml_type dst_type = t->type;
        bool is_quantizable = (nd == 2 && ne[0] >= 256 && ne[1] >= 256 &&
                               name.find("pos_bias") == std::string::npos);
        if (is_quantizable) {
            for (const auto & r : rules) {
                if (std::regex_search(name, r.re)) {
                    dst_type = r.type;
                    break;
                }
            }
            // Check block divisibility and imatrix requirement
            int64_t bs = ggml_blck_size(dst_type);
            if (bs > 1 && (ne[0] % bs) != 0) {
                std::printf("  note: %s ne[0]=%lld not divisible by %lld (%s) -> Q8_0\n",
                            name.c_str(), (long long) ne[0], (long long) bs, ggml_type_name(dst_type));
                dst_type = GGML_TYPE_Q8_0;
            }
            if (ggml_quantize_requires_imatrix(dst_type) && imat.find(name) == imat.end()) {
                std::printf("  note: %s missing imatrix for %s -> Q8_0\n",
                            name.c_str(), ggml_type_name(dst_type));
                dst_type = GGML_TYPE_Q8_0;
            }
        }

        int64_t nrows = 1;
        for (int d = 1; d < nd; ++d) nrows *= ne[d];
        size_t nb = ggml_row_size(dst_type, ne[0]) * (size_t) nrows;
        total_data_bytes += nb;
        total_data_bytes = (total_data_bytes + 31) & ~size_t{31};
        total_params += ggml_nelements(t);
        stats[dst_type].first += 1;
        stats[dst_type].second += nb;
        bool do_q = (dst_type != t->type);
        if (do_q) needed_inits.insert(dst_type);
        plan.push_back({t, nullptr, dst_type, nd, {ne[0], ne[1], ne[2], ne[3]}, do_q});
    }

    for (ggml_type dt : needed_inits) {
        ggml_quantize_init(dt);
    }

    size_t mem_size = total_data_bytes + (size_t) n_tensors * ggml_tensor_overhead() + 32 * 1024 * 1024;
    ggml_context * ctx_out = ggml_init({mem_size, nullptr, false});
    gguf_context * gguf_out = gguf_init_empty();
    gguf_set_kv(gguf_out, gguf_in);

    for (auto & e : plan) {
        e.dst = ggml_new_tensor(ctx_out, e.dst_type, e.dst_ndims, e.dst_ne);
        ggml_set_name(e.dst, e.src->name);
        gguf_add_tensor(gguf_out, e.dst);
    }

    std::atomic<size_t> next_idx{0};
    std::atomic<int> imat_used{0};
    std::atomic<int> err_flag{0};

    auto worker = [&]() {
        std::vector<float> fp32;
        while (true) {
            size_t idx = next_idx.fetch_add(1);
            if (idx >= plan.size()) break;
            auto & e = plan[idx];
            if (!e.quantize) {
                std::memcpy(e.dst->data, e.src->data, ggml_nbytes(e.src));
                continue;
            }
            if (!dequant_f32(e.src, fp32)) {
                err_flag.store(1);
                return;
            }
            const float * im = nullptr;
            auto it = imat.find(e.src->name);
            if (it != imat.end() && (int64_t) it->second.size() == e.dst->ne[0]) {
                im = it->second.data();
                imat_used.fetch_add(1);
            }
            int64_t n_per_row = e.dst->ne[0];
            int64_t nrows = 1;
            for (int d = 1; d < GGML_MAX_DIMS; ++d) nrows *= e.dst->ne[d];
            if (mxfp4_opt && e.dst_type == GGML_TYPE_MXFP4) {
                quantize_mxfp4_opt_imatrix(fp32.data(), e.dst->data, nrows, n_per_row, im);
            } else {
                ggml_quantize_chunk(e.dst_type, fp32.data(), e.dst->data, 0, nrows, n_per_row, im);
            }
        }
    };

    int nt = std::max(1, std::min(n_threads, (int) plan.size()));
    std::vector<std::thread> pool;
    for (int i = 0; i < nt; ++i) pool.emplace_back(worker);
    for (auto & th : pool) th.join();

    if (err_flag.load() != 0) {
        std::fprintf(stderr, "quantization failed\n");
        return 1;
    }

    if (!gguf_write_to_file(gguf_out, out_path.c_str(), false)) {
        std::fprintf(stderr, "gguf_write_to_file failed\n");
        return 1;
    }

    double bpw = (double) total_data_bytes * 8.0 / (double) total_params;
    std::printf("wrote %s: %.1f MB (%.2f bpw, squeezed=%d, imat_used=%d)\n",
                out_path.c_str(), (double) total_data_bytes / (1024.0 * 1024.0),
                bpw, squeezed, imat_used.load());
    for (const auto & kv : stats) {
        std::printf("  %-10s %4d tensors  %6.1f MB\n",
                    ggml_type_name(kv.first), kv.second.first, (double) kv.second.second / (1024.0 * 1024.0));
    }
    ggml_free(ctx_out);
    gguf_free(gguf_out);
    gguf_free(gguf_in);
    ggml_quantize_free();
    return 0;
}
