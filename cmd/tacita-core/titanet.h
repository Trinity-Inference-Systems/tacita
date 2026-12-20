#ifndef TACITA_TITANET_H
#define TACITA_TITANET_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct tacita_titanet tacita_titanet;

/* Load NVIDIA NeMo TitaNet-Small directly from nemo_en_titanet_small.onnx.
 * Skips the unused 12.8 MB classifier head and pre-fuses BatchNorm layers.
 * Returns NULL on I/O, format, or memory error. */
tacita_titanet *tacita_titanet_load_file(const char *path);

/* Load from an in-memory buffer (used by fuzzers and tests). */
tacita_titanet *tacita_titanet_load_bytes(const uint8_t *data, size_t size);

/* Free all weights and resources. Safe to pass NULL. */
void tacita_titanet_free(tacita_titanet *m);

/* Compute the 192-dimensional speaker embedding for 16 kHz mono float32 PCM
 * in [-1, 1]. Returns 0 on success, non-zero on invalid input or OOM.
 * Thread-safe (read-only weights, per-call scratch buffers). */
int tacita_titanet_embed(
    const tacita_titanet *m,
    const float *samples,
    int32_t n_samples,
    float out_emb[192]);

#ifdef __cplusplus
}
#endif

#endif /* TACITA_TITANET_H */
