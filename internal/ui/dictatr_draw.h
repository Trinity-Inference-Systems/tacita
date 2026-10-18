// Display-list ops produced by internal/overlay (Go) and replayed natively.
// The layout must match overlay.Op exactly (checked at startup).
#ifndef DICTATR_DRAW_H
#define DICTATR_DRAW_H

#include <stdint.h>

enum {
  DICTATR_RRECT = 1,
  DICTATR_CIRCLE = 2,
  DICTATR_PATH = 3,
  DICTATR_ARC = 4,
  DICTATR_TEXT = 5,
  DICTATR_CLIP_PUSH = 6,
  DICTATR_CLIP_POP = 7,
};

enum {
  DICTATR_FILL = 1 << 0,
  DICTATR_STROKE = 1 << 1,
  DICTATR_MONO = 1 << 2,
  DICTATR_SHADOW = 1 << 3,
};

enum { DICTATR_PATH_MOVE = 0, DICTATR_PATH_LINE = 1, DICTATR_PATH_CUBIC = 2, DICTATR_PATH_CLOSE = 3 };

typedef struct dictatr_op {
  uint8_t kind;
  uint8_t flags;
  uint8_t align;     // 0 left, 1 center, 2 right
  uint8_t truncate;  // 0 tail, 1 head, 2 none
  uint8_t weight;    // 0 regular, 1 medium, 2 semibold, 3 bold
  uint8_t lines;
  uint16_t pad;
  float x, y;
  float w, h;
  float r;
  float line_w;
  float fill[4];
  float stroke[4];
  float shadow[4];
  float shadow_blur;
  float shadow_dy;
  float font_size;
  float a0, a1;
  uint32_t off, len;
} dictatr_op;

#endif
