// AppKit host for the overlay, menu bar item, menus and Settings window.
#ifndef DICTATR_UI_DARWIN_H
#define DICTATR_UI_DARWIN_H

#include "dictatr_draw.h"

typedef struct dictatr_frame_info {
  int animating;
  int visible;
  int active;  // a session capsule (not the resting handle) is showing
  double offset_y;  // from the screen's vertical centre, down is positive
} dictatr_frame_info;

// Runs the AppKit loop until dictatr_ui_quit; calls dictatrUIReady once running.
void dictatr_ui_run(int overlay_w, int overlay_h, int show_overlay, int show_status);
void dictatr_ui_quit(void);
void dictatr_ui_request_frame(void);
void dictatr_ui_set_overlay_enabled(int enabled);
void dictatr_ui_set_status(const char *state);
void dictatr_ui_show_menu(const char *json, double x, double y);
void dictatr_ui_open_settings(const char *url, const char *token);
void dictatr_ui_reply_terminate(void);

// Drawing (draw_darwin.m).
void dictatr_replay(void *ctx, const dictatr_op *ops, int n, const char *text, const float *path, double scale);
int dictatr_render_png(const dictatr_op *ops, int n, const char *text, const float *path, int width, int height,
                   double scale, const float *backdrop, const char *out);
double dictatr_measure_text(const char *text, int len, float size, int weight, int mono);
// offsetof(dictatr_op, off), for the Go layout check.
unsigned long dictatr_op_off_offset(void);

#endif
