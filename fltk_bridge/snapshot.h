#pragma once

#ifdef __cplusplus
extern "C" {
#endif

typedef struct Fl_Widget Fl_Widget;

// Draws the widget off screen and returns malloc'ed RGBA pixels, or NULL.
extern unsigned char *go_fltk_Widget_capture(Fl_Widget *widget, int *width, int *height);
// Returns the top-level window that contains the widget, or NULL.
extern Fl_Widget *go_fltk_Widget_top_window(Fl_Widget *widget);

#ifdef __cplusplus
}
#endif
