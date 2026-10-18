// GTK 3 host for the overlay (X11, including XWayland) and cairo/pango
// replay of overlay display lists.
#ifndef DICTATR_UI_LINUX_H
#define DICTATR_UI_LINUX_H

#include "dictatr_draw.h"

typedef struct dictatr_frame_info {
  int animating;
  int visible;
  int active;
  double offset_y;
} dictatr_frame_info;

unsigned long dictatr_op_off_offset(void);

// Host (ui_linux.c). dictatr_gtk_init must run on the thread that calls
// dictatr_ui_run; every other entry point is safe from any thread unless noted.
int dictatr_gtk_init(void);
void dictatr_ui_run(int canvas_w, int canvas_h, int overlay);
void dictatr_ui_quit(void);
void dictatr_ui_request_frame(void);
void dictatr_ui_set_overlay_enabled(int enabled);
void dictatr_ui_open_uri(const char *uri);
// Input shape from x, y, w, h quadruples (UI thread, during a frame).
void dictatr_ui_set_input_rects(const float *rects, int n);
// Menus are built and shown on the UI thread.
void *dictatr_menu_new(void);
void dictatr_menu_add_item(void *menu, const char *title, const char *subtitle, const char *action, int checked,
                       int disabled, int header);
void dictatr_menu_add_separator(void *menu);
void *dictatr_menu_add_submenu(void *menu, const char *title);
void dictatr_menu_popup(void *menu);

// Drawing (draw_linux.c); usable without a display.
void dictatr_set_font_family(const char *family);
void dictatr_replay(void *cr, const dictatr_op *ops, int n, const char *text, const float *path);
double dictatr_measure_text(const char *text, int len, float size, int weight, int mono);
int dictatr_render_png(const dictatr_op *ops, int n, const char *text, const float *path, int width, int height,
                   double scale, const float *backdrop, const char *out);

#endif
