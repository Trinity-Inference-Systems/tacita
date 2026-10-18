// Cancellable speaker diarization through sherpa-onnx's C API.
//
// The Go binding exposes only the blocking Process(); this shim resolves the
// callback variant from the already-loaded libsherpa-onnx-c-api at runtime.
#ifndef DICTATR_DIARIZE_SHIM_H
#define DICTATR_DIARIZE_SHIM_H

#include <stdint.h>

typedef struct dictatr_segment {
  float start;
  float end;
  int32_t speaker;
  float confidence;
} dictatr_segment;

// Returns 0 on success; *out receives a copy owned by the caller (free with
// dictatr_free_segments). Non-zero means the C API could not be resolved/run.
int dictatr_diarize(const void *sd, const float *samples, int32_t n, uintptr_t handle,
                dictatr_segment **out, int32_t *count);

void dictatr_free_segments(dictatr_segment *segments);

#endif
