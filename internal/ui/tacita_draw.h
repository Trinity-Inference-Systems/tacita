// Display-list ops produced by internal/overlay (Go) and replayed natively.
// The layout must match overlay.Op exactly (checked at startup).
#ifndef TACITA_DRAW_H
#define TACITA_DRAW_H

#include <stdint.h>

enum {
  TACITA_RRECT = 1,
  TACITA_CIRCLE = 2,
  TACITA_PATH = 3,
  TACITA_ARC = 4,
  TACITA_TEXT = 5,
  TACITA_CLIP_PUSH = 6,
  TACITA_CLIP_POP = 7,
};

enum {
  TACITA_FILL = 1 << 0,
  TACITA_STROKE = 1 << 1,
  TACITA_MONO = 1 << 2,
  TACITA_SHADOW = 1 << 3,
};

enum { TACITA_PATH_MOVE = 0, TACITA_PATH_LINE = 1, TACITA_PATH_CUBIC = 2, TACITA_PATH_CLOSE = 3 };

typedef struct tacita_op {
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
} tacita_op;

#endif
