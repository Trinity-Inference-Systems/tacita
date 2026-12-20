#include "titanet.h"

#include <float.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#if defined(__APPLE__)
#define ACCELERATE_NEW_LAPACK
#include <Accelerate/Accelerate.h>
#endif

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

/* Expected tensor indices for nemo_en_titanet_small.onnx (63 tensors,
 * skipping the unused 12.8 MB [192, 16681] classifier head). */
enum {
    T_E0_DW = 0, T_E0_PW, T_E0_PB, T_E0_SE0, T_E0_SE2,

    T_E1_DW0, T_E1_PW0, T_E1_PB0,
    T_E1_DW1, T_E1_PW1, T_E1_PB1,
    T_E1_DW2, T_E1_PW2, T_E1_PB2,
    T_E1_SE0, T_E1_SE2, T_E1_RW, T_E1_RB,

    T_E2_DW0, T_E2_PW0, T_E2_PB0,
    T_E2_DW1, T_E2_PW1, T_E2_PB1,
    T_E2_DW2, T_E2_PW2, T_E2_PB2,
    T_E2_SE0, T_E2_SE2, T_E2_RW, T_E2_RB,

    T_E3_DW0, T_E3_PW0, T_E3_PB0,
    T_E3_DW1, T_E3_PW1, T_E3_PB1,
    T_E3_DW2, T_E3_PW2, T_E3_PB2,
    T_E3_SE0, T_E3_SE2, T_E3_RW, T_E3_RB,

    T_E4_DW, T_E4_PW, T_E4_PB, T_E4_SE0, T_E4_SE2,

    T_P_W0, T_P_B0,
    T_P_BN_G, T_P_BN_B, T_P_BN_M, T_P_BN_V,
    T_P_W2, T_P_B2,

    T_EMB_BN_G, T_EMB_BN_B, T_EMB_BN_M, T_EMB_BN_V,
    T_EMB_W, T_EMB_B,

    T_COUNT
};

typedef struct {
    const char *name;
    size_t count;
} tensor_spec;

static const tensor_spec kSpecs[T_COUNT] = {
    [T_E0_DW]  = {"encoder.encoder.0.mconv.0.conv.weight", 80 * 3},
    [T_E0_PW]  = {"onnx::Conv_575", 256 * 80},
    [T_E0_PB]  = {"onnx::Conv_576", 256},
    [T_E0_SE0] = {"onnx::MatMul_620", 256 * 32},
    [T_E0_SE2] = {"onnx::MatMul_621", 32 * 256},

    [T_E1_DW0] = {"encoder.encoder.1.mconv.0.conv.weight", 256 * 7},
    [T_E1_PW0] = {"onnx::Conv_578", 256 * 256},
    [T_E1_PB0] = {"onnx::Conv_579", 256},
    [T_E1_DW1] = {"encoder.encoder.1.mconv.5.conv.weight", 256 * 7},
    [T_E1_PW1] = {"onnx::Conv_581", 256 * 256},
    [T_E1_PB1] = {"onnx::Conv_582", 256},
    [T_E1_DW2] = {"encoder.encoder.1.mconv.10.conv.weight", 256 * 7},
    [T_E1_PW2] = {"onnx::Conv_584", 256 * 256},
    [T_E1_PB2] = {"onnx::Conv_585", 256},
    [T_E1_SE0] = {"onnx::MatMul_626", 256 * 32},
    [T_E1_SE2] = {"onnx::MatMul_627", 32 * 256},
    [T_E1_RW]  = {"onnx::Conv_587", 256 * 256},
    [T_E1_RB]  = {"onnx::Conv_588", 256},

    [T_E2_DW0] = {"encoder.encoder.2.mconv.0.conv.weight", 256 * 11},
    [T_E2_PW0] = {"onnx::Conv_590", 256 * 256},
    [T_E2_PB0] = {"onnx::Conv_591", 256},
    [T_E2_DW1] = {"encoder.encoder.2.mconv.5.conv.weight", 256 * 11},
    [T_E2_PW1] = {"onnx::Conv_593", 256 * 256},
    [T_E2_PB1] = {"onnx::Conv_594", 256},
    [T_E2_DW2] = {"encoder.encoder.2.mconv.10.conv.weight", 256 * 11},
    [T_E2_PW2] = {"onnx::Conv_596", 256 * 256},
    [T_E2_PB2] = {"onnx::Conv_597", 256},
    [T_E2_SE0] = {"onnx::MatMul_632", 256 * 32},
    [T_E2_SE2] = {"onnx::MatMul_633", 32 * 256},
    [T_E2_RW]  = {"onnx::Conv_599", 256 * 256},
    [T_E2_RB]  = {"onnx::Conv_600", 256},

    [T_E3_DW0] = {"encoder.encoder.3.mconv.0.conv.weight", 256 * 15},
    [T_E3_PW0] = {"onnx::Conv_602", 256 * 256},
    [T_E3_PB0] = {"onnx::Conv_603", 256},
    [T_E3_DW1] = {"encoder.encoder.3.mconv.5.conv.weight", 256 * 15},
    [T_E3_PW1] = {"onnx::Conv_605", 256 * 256},
    [T_E3_PB1] = {"onnx::Conv_606", 256},
    [T_E3_DW2] = {"encoder.encoder.3.mconv.10.conv.weight", 256 * 15},
    [T_E3_PW2] = {"onnx::Conv_608", 256 * 256},
    [T_E3_PB2] = {"onnx::Conv_609", 256},
    [T_E3_SE0] = {"onnx::MatMul_638", 256 * 32},
    [T_E3_SE2] = {"onnx::MatMul_639", 32 * 256},
    [T_E3_RW]  = {"onnx::Conv_611", 256 * 256},
    [T_E3_RB]  = {"onnx::Conv_612", 256},

    [T_E4_DW]  = {"encoder.encoder.4.mconv.0.conv.weight", 256 * 1},
    [T_E4_PW]  = {"onnx::Conv_614", 3072 * 256},
    [T_E4_PB]  = {"onnx::Conv_615", 3072},
    [T_E4_SE0] = {"onnx::MatMul_644", 3072 * 384},
    [T_E4_SE2] = {"onnx::MatMul_645", 384 * 3072},

    [T_P_W0]   = {"decoder._pooling.attention_layer.0.conv_layer.weight", 128 * 9216},
    [T_P_B0]   = {"decoder._pooling.attention_layer.0.conv_layer.bias", 128},
    [T_P_BN_G] = {"decoder._pooling.attention_layer.0.bn.weight", 128},
    [T_P_BN_B] = {"decoder._pooling.attention_layer.0.bn.bias", 128},
    [T_P_BN_M] = {"decoder._pooling.attention_layer.0.bn.running_mean", 128},
    [T_P_BN_V] = {"decoder._pooling.attention_layer.0.bn.running_var", 128},
    [T_P_W2]   = {"decoder._pooling.attention_layer.2.weight", 3072 * 128},
    [T_P_B2]   = {"decoder._pooling.attention_layer.2.bias", 3072},

    [T_EMB_BN_G] = {"decoder.emb_layers.0.0.weight", 6144},
    [T_EMB_BN_B] = {"decoder.emb_layers.0.0.bias", 6144},
    [T_EMB_BN_M] = {"decoder.emb_layers.0.0.running_mean", 6144},
    [T_EMB_BN_V] = {"decoder.emb_layers.0.0.running_var", 6144},
    [T_EMB_W]    = {"decoder.emb_layers.0.1.weight", 192 * 6144},
    [T_EMB_B]    = {"decoder.emb_layers.0.1.bias", 192},
};

struct tacita_titanet {
    float *w[T_COUNT];
    /* Pre-fused BatchNorm affine params */
    float p_bn_scale[128];
    float p_bn_shift[128];
    float emb_bn_scale[6144];
    float emb_bn_shift[6144];
    /* Split pooling weight [128, 3072] contiguous views for 3x faster pooling */
    float *p_w0_x;
    float *p_w0_mean;
    float *p_w0_std;
    /* Precomputed 80-mel Slaney filterbank (0..7600 Hz, 257 FFT bins) & Hann window */
    float mel_fb[80 * 257];
    float hann[400];
};

/* ---------------- Bounds-checked Protobuf Wire Reader ---------------- */

static int pb_varint(const uint8_t **p, const uint8_t *end, uint64_t *out) {
    uint64_t val = 0;
    unsigned shift = 0;
    while (*p < end) {
        uint8_t b = *(*p)++;
        if (shift >= 64) return 0;
        val |= ((uint64_t)(b & 0x7Fu)) << shift;
        if ((b & 0x80u) == 0) {
            *out = val;
            return 1;
        }
        shift += 7;
    }
    return 0;
}

static int pb_skip(const uint8_t **p, const uint8_t *end, uint32_t wire) {
    uint64_t len = 0;
    switch (wire) {
        case 0: return pb_varint(p, end, &len);
        case 1:
            if ((size_t)(end - *p) < 8) return 0;
            *p += 8;
            return 1;
        case 2:
            if (!pb_varint(p, end, &len)) return 0;
            if (len > (uint64_t)(end - *p)) return 0;
            *p += len;
            return 1;
        case 5:
            if ((size_t)(end - *p) < 4) return 0;
            *p += 4;
            return 1;
        default:
            return 0;
    }
}

static int find_tensor_slot(const char *name, size_t len) {
    for (int i = 0; i < T_COUNT; i++) {
        if (strlen(kSpecs[i].name) == len && memcmp(kSpecs[i].name, name, len) == 0) {
            return i;
        }
    }
    return -1;
}

static int parse_tensor_proto(tacita_titanet *m, const uint8_t *p, const uint8_t *end) {
    const uint8_t *name_ptr = NULL;
    size_t name_len = 0;
    const uint8_t *raw_ptr = NULL;
    size_t raw_len = 0;
    int32_t data_type = 0;

    /* Pass 1: find name, data_type, raw_data. */
    const uint8_t *cur = p;
    while (cur < end) {
        uint64_t tag = 0;
        if (!pb_varint(&cur, end, &tag)) return 0;
        uint32_t field = (uint32_t)(tag >> 3);
        uint32_t wire = (uint32_t)(tag & 7u);
        if (field == 2 && wire == 0) {
            uint64_t dt = 0;
            if (!pb_varint(&cur, end, &dt)) return 0;
            data_type = (int32_t)dt;
        } else if (field == 8 && wire == 2) {
            uint64_t l = 0;
            if (!pb_varint(&cur, end, &l) || l > (uint64_t)(end - cur)) return 0;
            name_ptr = cur;
            name_len = (size_t)l;
            cur += l;
        } else if (field == 9 && wire == 2) {
            uint64_t l = 0;
            if (!pb_varint(&cur, end, &l) || l > (uint64_t)(end - cur)) return 0;
            raw_ptr = cur;
            raw_len = (size_t)l;
            cur += l;
        } else {
            if (!pb_skip(&cur, end, wire)) return 0;
        }
    }

    if (!name_ptr || name_len == 0) return 1;
    int slot = find_tensor_slot((const char *)name_ptr, name_len);
    if (slot < 0) return 1; /* Ignore unused tensors (e.g. classifier head). */
    if (data_type != 1) return 0; /* Must be FLOAT32. */

    size_t want_bytes = kSpecs[slot].count * sizeof(float);
    if (raw_ptr != NULL) {
        if (raw_len != want_bytes) return 0;
        float *buf = (float *)malloc(want_bytes);
        if (!buf) return 0;
        memcpy(buf, raw_ptr, want_bytes);
        free(m->w[slot]);
        m->w[slot] = buf;
        return 1;
    }

    /* Fallback: field 4 (packed or unpacked float_data). */
    float *buf = (float *)malloc(want_bytes);
    if (!buf) return 0;
    size_t got = 0;
    cur = p;
    while (cur < end) {
        uint64_t tag = 0;
        if (!pb_varint(&cur, end, &tag)) { free(buf); return 0; }
        uint32_t field = (uint32_t)(tag >> 3);
        uint32_t wire = (uint32_t)(tag & 7u);
        if (field == 4 && wire == 2) {
            uint64_t l = 0;
            if (!pb_varint(&cur, end, &l) || l > (uint64_t)(end - cur) || (l & 3u) != 0) {
                free(buf); return 0;
            }
            size_t n = (size_t)(l / 4);
            if (got + n > kSpecs[slot].count) { free(buf); return 0; }
            memcpy(buf + got, cur, (size_t)l);
            got += n;
            cur += l;
        } else if (field == 4 && wire == 5) {
            if ((size_t)(end - cur) < 4 || got >= kSpecs[slot].count) { free(buf); return 0; }
            memcpy(buf + got, cur, 4);
            got++;
            cur += 4;
        } else {
            if (!pb_skip(&cur, end, wire)) { free(buf); return 0; }
        }
    }
    if (got != kSpecs[slot].count) { free(buf); return 0; }
    free(m->w[slot]);
    m->w[slot] = buf;
    return 1;
}

static int parse_graph_proto(tacita_titanet *m, const uint8_t *p, const uint8_t *end) {
    while (p < end) {
        uint64_t tag = 0;
        if (!pb_varint(&p, end, &tag)) return 0;
        uint32_t field = (uint32_t)(tag >> 3);
        uint32_t wire = (uint32_t)(tag & 7u);
        if (field == 5 && wire == 2) {
            uint64_t l = 0;
            if (!pb_varint(&p, end, &l) || l > (uint64_t)(end - p)) return 0;
            if (!parse_tensor_proto(m, p, p + l)) return 0;
            p += l;
        } else {
            if (!pb_skip(&p, end, wire)) return 0;
        }
    }
    return 1;
}

/* ---------------- Precomputed Slaney Mel Filterbank & Hann ---------------- */

static double hz_to_mel_slaney(double f) {
    const double f_sp = 200.0 / 3.0;
    const double min_log_hz = 1000.0;
    const double min_log_mel = min_log_hz / f_sp;
    const double logstep = log(6.4) / 27.0;
    return (f >= min_log_hz) ? (min_log_mel + log(f / min_log_hz) / logstep) : (f / f_sp);
}

static double mel_to_hz_slaney(double m) {
    const double f_sp = 200.0 / 3.0;
    const double min_log_hz = 1000.0;
    const double min_log_mel = min_log_hz / f_sp;
    const double logstep = log(6.4) / 27.0;
    return (m >= min_log_mel) ? (min_log_hz * exp(logstep * (m - min_log_mel))) : (f_sp * m);
}

static void init_frontend(tacita_titanet *m) {
    for (int i = 0; i < 400; i++) {
        m->hann[i] = (float)(0.5 - 0.5 * cos(2.0 * M_PI * i / 399.0));
    }
    double m_lo = hz_to_mel_slaney(0.0);
    double m_hi = hz_to_mel_slaney(7600.0);
    double f_pts[82];
    for (int i = 0; i < 82; i++) {
        double mp = m_lo + (m_hi - m_lo) * (double)i / 81.0;
        f_pts[i] = mel_to_hz_slaney(mp);
    }
    for (int i = 0; i < 80; i++) {
        double l = f_pts[i], c = f_pts[i + 1], r = f_pts[i + 2];
        double norm = 2.0 / (r - l);
        for (int b = 0; b < 257; b++) {
            double freq = 8000.0 * (double)b / 256.0;
            double up = (freq - l) / (c - l + 1e-12);
            double dn = (r - freq) / (r - c + 1e-12);
            double v = up < dn ? up : dn;
            if (v < 0.0) v = 0.0;
            m->mel_fb[i * 257 + b] = (float)(v * norm);
        }
    }
}

tacita_titanet *tacita_titanet_load_bytes(const uint8_t *data, size_t size) {
    if (!data || size < 16 || size > 128u * 1024u * 1024u) return NULL;
    tacita_titanet *m = (tacita_titanet *)calloc(1, sizeof(tacita_titanet));
    if (!m) return NULL;

    const uint8_t *p = data;
    const uint8_t *end = data + size;
    int saw_graph = 0;
    while (p < end) {
        uint64_t tag = 0;
        if (!pb_varint(&p, end, &tag)) { tacita_titanet_free(m); return NULL; }
        uint32_t field = (uint32_t)(tag >> 3);
        uint32_t wire = (uint32_t)(tag & 7u);
        if (field == 7 && wire == 2) {
            uint64_t l = 0;
            if (!pb_varint(&p, end, &l) || l > (uint64_t)(end - p)) {
                tacita_titanet_free(m); return NULL;
            }
            if (!parse_graph_proto(m, p, p + l)) {
                tacita_titanet_free(m); return NULL;
            }
            saw_graph = 1;
            p += l;
        } else {
            if (!pb_skip(&p, end, wire)) { tacita_titanet_free(m); return NULL; }
        }
    }
    if (!saw_graph) { tacita_titanet_free(m); return NULL; }
    for (int i = 0; i < T_COUNT; i++) {
        if (!m->w[i]) { tacita_titanet_free(m); return NULL; }
    }

    /* Pre-fuse BatchNorm affine transforms. */
    for (int c = 0; c < 128; c++) {
        float sc = m->w[T_P_BN_G][c] / sqrtf(m->w[T_P_BN_V][c] + 1e-5f);
        m->p_bn_scale[c] = sc;
        m->p_bn_shift[c] = m->w[T_P_BN_B][c] - m->w[T_P_BN_M][c] * sc;
    }
    for (int c = 0; c < 6144; c++) {
        float sc = m->w[T_EMB_BN_G][c] / sqrtf(m->w[T_EMB_BN_V][c] + 1e-5f);
        m->emb_bn_scale[c] = sc;
        m->emb_bn_shift[c] = m->w[T_EMB_BN_B][c] - m->w[T_EMB_BN_M][c] * sc;
    }

    /* Split [128, 9216] pooling weight into three contiguous [128, 3072] blocks
     * and free the original 4.7 MB interleaved tensor. */
    m->p_w0_x = (float *)malloc(128 * 3072 * sizeof(float));
    m->p_w0_mean = (float *)malloc(128 * 3072 * sizeof(float));
    m->p_w0_std = (float *)malloc(128 * 3072 * sizeof(float));
    if (!m->p_w0_x || !m->p_w0_mean || !m->p_w0_std) {
        tacita_titanet_free(m);
        return NULL;
    }
    for (int r = 0; r < 128; r++) {
        const float *row = m->w[T_P_W0] + (size_t)r * 9216;
        memcpy(m->p_w0_x + (size_t)r * 3072, row, 3072 * sizeof(float));
        memcpy(m->p_w0_mean + (size_t)r * 3072, row + 3072, 3072 * sizeof(float));
        memcpy(m->p_w0_std + (size_t)r * 3072, row + 6144, 3072 * sizeof(float));
    }
    free(m->w[T_P_W0]);
    m->w[T_P_W0] = NULL;

    init_frontend(m);
    return m;
}

tacita_titanet *tacita_titanet_load_file(const char *path) {
    if (!path || !*path) return NULL;
    FILE *f = fopen(path, "rb");
    if (!f) return NULL;
    if (fseek(f, 0, SEEK_END) != 0) { fclose(f); return NULL; }
    long sz = ftell(f);
    if (sz < 16 || sz > 128L * 1024L * 1024L) { fclose(f); return NULL; }
    rewind(f);
    uint8_t *buf = (uint8_t *)malloc((size_t)sz);
    if (!buf) { fclose(f); return NULL; }
    size_t rd = fread(buf, 1, (size_t)sz, f);
    fclose(f);
    if (rd != (size_t)sz) { free(buf); return NULL; }
    tacita_titanet *m = tacita_titanet_load_bytes(buf, (size_t)sz);
    free(buf);
    return m;
}

void tacita_titanet_free(tacita_titanet *m) {
    if (!m) return;
    for (int i = 0; i < T_COUNT; i++) free(m->w[i]);
    free(m->p_w0_x);
    free(m->p_w0_mean);
    free(m->p_w0_std);
    free(m);
}

/* ---------------- Math Primitives (FFT + SGEMM + Convs) ---------------- */

static void fft512_real(const float in[512], float power[257]) {
    float re[512], im[512];
    /* Bit-reversal permutation for N=512 (9 bits). */
    for (unsigned i = 0; i < 512; i++) {
        unsigned r = 0, x = i;
        for (int b = 0; b < 9; b++) {
            r = (r << 1) | (x & 1u);
            x >>= 1;
        }
        re[r] = in[i];
        im[r] = 0.0f;
    }
    for (int len = 2; len <= 512; len <<= 1) {
        int half = len >> 1;
        double ang = -2.0 * M_PI / (double)len;
        float wlen_r = (float)cos(ang);
        float wlen_i = (float)sin(ang);
        for (int i = 0; i < 512; i += len) {
            float wr = 1.0f, wi = 0.0f;
            for (int j = 0; j < half; j++) {
                float u_r = re[i + j], u_i = im[i + j];
                float v_r = re[i + j + half] * wr - im[i + j + half] * wi;
                float v_i = re[i + j + half] * wi + im[i + j + half] * wr;
                re[i + j] = u_r + v_r;
                im[i + j] = u_i + v_i;
                re[i + j + half] = u_r - v_r;
                im[i + j + half] = u_i - v_i;
                float nwr = wr * wlen_r - wi * wlen_i;
                wi = wr * wlen_i + wi * wlen_r;
                wr = nwr;
            }
        }
    }
    for (int k = 0; k < 257; k++) {
        power[k] = re[k] * re[k] + im[k] * im[k];
    }
}

/* C[M x N] = A[M x K] * B[K x N] + bias[M] (bias optional). */
static void sgemm_bias(int M, int N, int K,
                       const float * restrict A,
                       const float * restrict B,
                       const float * restrict bias,
                       float * restrict C) {
#if defined(__APPLE__)
    cblas_sgemm(CblasRowMajor, CblasNoTrans, CblasNoTrans,
                M, N, K, 1.0f, A, K, B, N, 0.0f, C, N);
    if (bias) {
        for (int i = 0; i < M; i++) {
            float b = bias[i];
            float *ci = C + (size_t)i * N;
            for (int j = 0; j < N; j++) ci[j] += b;
        }
    }
#else
    /* Initialize C with bias (or 0) and accumulate in cache-friendly ikj tiles
     * so LLVM/GCC auto-vectorizes the inner j loop with NEON / AVX2 FMA. */
    for (int i = 0; i < M; i++) {
        float b = bias ? bias[i] : 0.0f;
        float * restrict ci = C + (size_t)i * N;
        for (int j = 0; j < N; j++) ci[j] = b;
    }
    const int BM = 64, BK = 64;
    for (int ii = 0; ii < M; ii += BM) {
        int i_end = ii + BM < M ? ii + BM : M;
        for (int kk = 0; kk < K; kk += BK) {
            int k_end = kk + BK < K ? kk + BK : K;
            int i = ii;
            for (; i + 3 < i_end; i += 4) {
                float * restrict c0 = C + (size_t)(i + 0) * N;
                float * restrict c1 = C + (size_t)(i + 1) * N;
                float * restrict c2 = C + (size_t)(i + 2) * N;
                float * restrict c3 = C + (size_t)(i + 3) * N;
                const float * restrict a0 = A + (size_t)(i + 0) * K;
                const float * restrict a1 = A + (size_t)(i + 1) * K;
                const float * restrict a2 = A + (size_t)(i + 2) * K;
                const float * restrict a3 = A + (size_t)(i + 3) * K;
                for (int k = kk; k < k_end; k++) {
                    float v0 = a0[k], v1 = a1[k], v2 = a2[k], v3 = a3[k];
                    const float * restrict bk = B + (size_t)k * N;
                    for (int j = 0; j < N; j++) {
                        float bj = bk[j];
                        c0[j] += v0 * bj;
                        c1[j] += v1 * bj;
                        c2[j] += v2 * bj;
                        c3[j] += v3 * bj;
                    }
                }
            }
            for (; i < i_end; i++) {
                float * restrict ci = C + (size_t)i * N;
                const float * restrict ai = A + (size_t)i * K;
                for (int k = kk; k < k_end; k++) {
                    float aik = ai[k];
                    const float * restrict bk = B + (size_t)k * N;
                    for (int j = 0; j < N; j++) ci[j] += aik * bk[j];
                }
            }
        }
    }
#endif
}

static void dwconv1d(int C, int T, int K,
                     const float * restrict in,
                     const float * restrict w,
                     float * restrict out) {
    int pad = K / 2;
    for (int c = 0; c < C; c++) {
        const float * restrict xc = in + (size_t)c * T;
        const float * restrict wc = w + (size_t)c * K;
        float * restrict yc = out + (size_t)c * T;
        for (int t = 0; t < T; t++) yc[t] = 0.0f;
        for (int k = 0; k < K; k++) {
            float wk = wc[k];
            int shift = k - pad;
            int t0 = shift < 0 ? -shift : 0;
            int t1 = shift > 0 ? T - shift : T;
            for (int t = t0; t < t1; t++) {
                yc[t] += xc[t + shift] * wk;
            }
        }
    }
}

static void relu_inplace(float *x, size_t n) {
    for (size_t i = 0; i < n; i++) {
        if (x[i] < 0.0f) x[i] = 0.0f;
    }
}

/* Squeeze-Excite in-place: x[C, T], fc0[C, H], fc2[H, C]. */
static void se_inplace(int C, int H, int T,
                       float * restrict x,
                       const float * restrict fc0,
                       const float * restrict fc2) {
    float mean[3072];
    float hid[384];
    float invT = 1.0f / (float)T;
    for (int c = 0; c < C; c++) {
        const float *xc = x + (size_t)c * T;
        float s = 0.0f;
        for (int t = 0; t < T; t++) s += xc[t];
        mean[c] = s * invT;
    }
    for (int h = 0; h < H; h++) {
        float acc = 0.0f;
        for (int c = 0; c < C; c++) acc += mean[c] * fc0[(size_t)c * H + h];
        hid[h] = acc > 0.0f ? acc : 0.0f;
    }
    for (int c = 0; c < C; c++) {
        float acc = 0.0f;
        for (int h = 0; h < H; h++) acc += hid[h] * fc2[(size_t)h * C + c];
        float g = 1.0f / (1.0f + expf(-acc));
        float *xc = x + (size_t)c * T;
        for (int t = 0; t < T; t++) xc[t] *= g;
    }
}

static void run_megablock(const tacita_titanet *m, int T, int K,
                          int dw0, int pw0, int pb0,
                          int dw1, int pw1, int pb1,
                          int dw2, int pw2, int pb2,
                          int se0, int se2, int rw, int rb,
                          float *x, float *a, float *b, float *res) {
    sgemm_bias(256, T, 256, m->w[rw], x, m->w[rb], res);

    dwconv1d(256, T, K, x, m->w[dw0], a);
    sgemm_bias(256, T, 256, m->w[pw0], a, m->w[pb0], b);
    relu_inplace(b, (size_t)256 * T);

    dwconv1d(256, T, K, b, m->w[dw1], a);
    sgemm_bias(256, T, 256, m->w[pw1], a, m->w[pb1], b);
    relu_inplace(b, (size_t)256 * T);

    dwconv1d(256, T, K, b, m->w[dw2], a);
    sgemm_bias(256, T, 256, m->w[pw2], a, m->w[pb2], b);
    se_inplace(256, 32, T, b, m->w[se0], m->w[se2]);

    size_t n = (size_t)256 * T;
    for (size_t i = 0; i < n; i++) {
        float v = b[i] + res[i];
        x[i] = v > 0.0f ? v : 0.0f;
    }
}

int tacita_titanet_embed(
    const tacita_titanet *m,
    const float *samples,
    int32_t n_samples,
    float out_emb[192]) {
    if (!m || !samples || !out_emb || n_samples < 400 || n_samples > 16000 * 60) {
        return -1;
    }
    int T = 1 + (n_samples - 400) / 160;
    if (T <= 0) return -1;

    /* Compute 80-mel log-spectrogram [80, T] with per-feature normalization. */
    float *mel = (float *)malloc((size_t)80 * T * sizeof(float));
    if (!mel) return -2;

    float frame[512];
    float power[257];
    for (int t = 0; t < T; t++) {
        const float *src = samples + (size_t)t * 160;
        float prev = src[0];
        if (!isfinite(prev)) prev = 0.0f;
        frame[0] = prev * 0.03f * m->hann[0];
        for (int i = 1; i < 400; i++) {
            float cur = src[i];
            if (!isfinite(cur)) cur = 0.0f;
            frame[i] = (cur - 0.97f * prev) * m->hann[i];
            prev = cur;
        }
        memset(frame + 400, 0, 112 * sizeof(float));
        fft512_real(frame, power);
        for (int f = 0; f < 80; f++) {
            const float *fb = m->mel_fb + (size_t)f * 257;
            float e = 0.0f;
            for (int b = 0; b < 257; b++) e += power[b] * fb[b];
            if (e < FLT_EPSILON) e = FLT_EPSILON;
            mel[(size_t)f * T + t] = logf(e);
        }
    }
    for (int f = 0; f < 80; f++) {
        float *row = mel + (size_t)f * T;
        double sum = 0.0;
        for (int t = 0; t < T; t++) sum += row[t];
        float mu = (float)(sum / (double)T);
        double var = 0.0;
        for (int t = 0; t < T; t++) {
            double d = (double)row[t] - mu;
            var += d * d;
        }
        float inv_sd = 1.0f / (sqrtf((float)(var / (double)T)) + 1e-5f);
        for (int t = 0; t < T; t++) row[t] = (row[t] - mu) * inv_sd;
    }

    /* Scratch buffers sized cleanly to T. */
    float *buf_x   = (float *)malloc((size_t)256 * T * sizeof(float));
    float *buf_a   = (float *)malloc((size_t)256 * T * sizeof(float));
    float *buf_b   = (float *)malloc((size_t)256 * T * sizeof(float));
    float *buf_res = (float *)malloc((size_t)256 * T * sizeof(float));
    float *ep      = (float *)malloc((size_t)3072 * T * sizeof(float));
    float *att_h   = (float *)malloc((size_t)128 * T * sizeof(float));
    float *alpha   = (float *)malloc((size_t)3072 * T * sizeof(float));
    if (!buf_x || !buf_a || !buf_b || !buf_res || !ep || !att_h || !alpha) {
        free(mel); free(buf_x); free(buf_a); free(buf_b); free(buf_res);
        free(ep); free(att_h); free(alpha);
        return -2;
    }

    /* encoder.0 (prolog) */
    dwconv1d(80, T, 3, mel, m->w[T_E0_DW], buf_a);
    sgemm_bias(256, T, 80, m->w[T_E0_PW], buf_a, m->w[T_E0_PB], buf_x);
    se_inplace(256, 32, T, buf_x, m->w[T_E0_SE0], m->w[T_E0_SE2]);
    relu_inplace(buf_x, (size_t)256 * T);

    /* encoder.1..3 (3 mega-blocks, K = 7, 11, 15) */
    run_megablock(m, T, 7,
                  T_E1_DW0, T_E1_PW0, T_E1_PB0, T_E1_DW1, T_E1_PW1, T_E1_PB1,
                  T_E1_DW2, T_E1_PW2, T_E1_PB2, T_E1_SE0, T_E1_SE2, T_E1_RW, T_E1_RB,
                  buf_x, buf_a, buf_b, buf_res);
    run_megablock(m, T, 11,
                  T_E2_DW0, T_E2_PW0, T_E2_PB0, T_E2_DW1, T_E2_PW1, T_E2_PB1,
                  T_E2_DW2, T_E2_PW2, T_E2_PB2, T_E2_SE0, T_E2_SE2, T_E2_RW, T_E2_RB,
                  buf_x, buf_a, buf_b, buf_res);
    run_megablock(m, T, 15,
                  T_E3_DW0, T_E3_PW0, T_E3_PB0, T_E3_DW1, T_E3_PW1, T_E3_PB1,
                  T_E3_DW2, T_E3_PW2, T_E3_PB2, T_E3_SE0, T_E3_SE2, T_E3_RW, T_E3_RB,
                  buf_x, buf_a, buf_b, buf_res);

    /* encoder.4 (epilog, K = 1 depthwise + 256->3072 pointwise + SE + ReLU) */
    dwconv1d(256, T, 1, buf_x, m->w[T_E4_DW], buf_a);
    sgemm_bias(3072, T, 256, m->w[T_E4_PW], buf_a, m->w[T_E4_PB], ep);
    se_inplace(3072, 384, T, ep, m->w[T_E4_SE0], m->w[T_E4_SE2]);
    relu_inplace(ep, (size_t)3072 * T);

    /* Attentive Statistics Pooling (3x faster split-bias formulation). */
    float ep_mean[3072], ep_std[3072], att_bias[128];
    float invT = 1.0f / (float)T;
    for (int c = 0; c < 3072; c++) {
        const float *row = ep + (size_t)c * T;
        double s = 0.0;
        for (int t = 0; t < T; t++) s += row[t];
        float mu = (float)(s * invT);
        ep_mean[c] = mu;
        double v = 0.0;
        for (int t = 0; t < T; t++) {
            double d = (double)row[t] - mu;
            v += d * d;
        }
        float vf = (float)(v * invT);
        ep_std[c] = sqrtf(vf > 1e-10f ? vf : 1e-10f);
    }
    for (int r = 0; r < 128; r++) {
        const float *wm = m->p_w0_mean + (size_t)r * 3072;
        const float *ws = m->p_w0_std + (size_t)r * 3072;
        float acc = m->w[T_P_B0][r];
        for (int c = 0; c < 3072; c++) {
            acc += wm[c] * ep_mean[c] + ws[c] * ep_std[c];
        }
        att_bias[r] = acc;
    }
    sgemm_bias(128, T, 3072, m->p_w0_x, ep, att_bias, att_h);
    for (int r = 0; r < 128; r++) {
        float sc = m->p_bn_scale[r];
        float sh = m->p_bn_shift[r];
        float *row = att_h + (size_t)r * T;
        for (int t = 0; t < T; t++) {
            float v = row[t] > 0.0f ? row[t] : 0.0f;
            row[t] = tanhf(v * sc + sh);
        }
    }
    sgemm_bias(3072, T, 128, m->w[T_P_W2], att_h, m->w[T_P_B2], alpha);

    float stat[6144];
    for (int c = 0; c < 3072; c++) {
        float *arow = alpha + (size_t)c * T;
        const float *xrow = ep + (size_t)c * T;
        float mx = arow[0];
        for (int t = 1; t < T; t++) if (arow[t] > mx) mx = arow[t];
        float sum = 0.0f;
        for (int t = 0; t < T; t++) {
            float e = expf(arow[t] - mx);
            arow[t] = e;
            sum += e;
        }
        float inv = 1.0f / sum;
        float wmean = 0.0f;
        for (int t = 0; t < T; t++) {
            arow[t] *= inv;
            wmean += arow[t] * xrow[t];
        }
        float wvar = 0.0f;
        for (int t = 0; t < T; t++) {
            float d = xrow[t] - wmean;
            wvar += arow[t] * d * d;
        }
        stat[c] = wmean;
        stat[3072 + c] = sqrtf(wvar > 1e-10f ? wvar : 1e-10f);
    }

    /* Final BN + 6144->192 projection. */
    for (int c = 0; c < 6144; c++) {
        stat[c] = stat[c] * m->emb_bn_scale[c] + m->emb_bn_shift[c];
    }
    for (int o = 0; o < 192; o++) {
        const float *wrow = m->w[T_EMB_W] + (size_t)o * 6144;
        float acc = m->w[T_EMB_B][o];
        for (int c = 0; c < 6144; c++) acc += wrow[c] * stat[c];
        out_emb[o] = acc;
    }

    free(mel); free(buf_x); free(buf_a); free(buf_b); free(buf_res);
    free(ep); free(att_h); free(alpha);
    return 0;
}
