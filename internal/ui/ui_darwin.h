// AppKit host for the overlay, menu bar item, menus and Settings window.
#ifndef TACITA_UI_DARWIN_H
#define TACITA_UI_DARWIN_H

#include "tacita_draw.h"

typedef struct tacita_frame_info {
  int animating;
  int visible;
  int active;  // a session capsule (not the resting handle) is showing
  double offset_y;  // from the screen's vertical centre, down is positive
} tacita_frame_info;

// Runs the AppKit loop until tacita_ui_quit; calls tacitaUIReady once running.
void tacita_ui_run(int overlay_w, int overlay_h, int show_overlay, int show_status);
void tacita_ui_quit(void);
void tacita_ui_request_frame(void);
void tacita_ui_set_overlay_enabled(int enabled);
void tacita_ui_set_status(const char *state);
void tacita_ui_show_menu(const char *json, double x, double y);
void tacita_ui_open_settings(const char *url, const char *token);
void tacita_ui_reply_terminate(void);

// Drawing (draw_darwin.m).
void tacita_replay(void *ctx, const tacita_op *ops, int n, const char *text, const float *path, double scale);
int tacita_render_png(const tacita_op *ops, int n, const char *text, const float *path, int width, int height,
                   double scale, const float *backdrop, const char *out);
double tacita_measure_text(const char *text, int len, float size, int weight, int mono);
// offsetof(tacita_op, off), for the Go layout check.
unsigned long tacita_op_off_offset(void);

#endif
