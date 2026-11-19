// GTK 3 host for the overlay (X11, including XWayland) and cairo/pango
// replay of overlay display lists.
#ifndef TACITA_UI_LINUX_H
#define TACITA_UI_LINUX_H

#include "tacita_draw.h"

typedef struct tacita_frame_info {
  int animating;
  int visible;
  int active;
  double offset_y;
} tacita_frame_info;

unsigned long tacita_op_off_offset(void);

// Host (ui_linux.c). tacita_gtk_init must run on the thread that calls
// tacita_ui_run; every other entry point is safe from any thread unless noted.
int tacita_gtk_init(void);
void tacita_ui_run(int canvas_w, int canvas_h, int overlay);
void tacita_ui_quit(void);
void tacita_ui_request_frame(void);
void tacita_ui_set_overlay_enabled(int enabled);
void tacita_ui_open_uri(const char *uri);
// Input shape from x, y, w, h quadruples (UI thread, during a frame).
void tacita_ui_set_input_rects(const float *rects, int n);
// Menus are built and shown on the UI thread.
void *tacita_menu_new(void);
void tacita_menu_add_item(void *menu, const char *title, const char *subtitle, const char *action, int checked,
                       int disabled, int header);
void tacita_menu_add_separator(void *menu);
void *tacita_menu_add_submenu(void *menu, const char *title);
void tacita_menu_popup(void *menu);

// Drawing (draw_linux.c); usable without a display.
void tacita_set_font_family(const char *family);
void tacita_replay(void *cr, const tacita_op *ops, int n, const char *text, const float *path);
double tacita_measure_text(const char *text, int len, float size, int weight, int mono);
int tacita_render_png(const tacita_op *ops, int n, const char *text, const float *path, int width, int height,
                   double scale, const float *backdrop, const char *out);

#endif
