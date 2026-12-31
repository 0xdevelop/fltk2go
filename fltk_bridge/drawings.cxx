#include "drawings.h"

#include <FL/fl_draw.H>
#include <FL/platform.H>
#include <FL/Enumerations.H>


void go_fltk_color(unsigned int color) {
  fl_color((Fl_Color)color);
}
void go_fltk_set_draw_font(int font, int size) {
  fl_font((Fl_Font)font, size);
}
int go_fltk_draw_font() {
	return fl_font();
}
int go_fltk_draw_font_size() {
	return fl_size();
}
void go_fltk_draw(const char* text, int x, int y, int w, int h, unsigned int align) {
  fl_draw(text, x, y, w, h, (Fl_Align)align);
}
void go_fltk_draw_box(int boxType, int x, int y, int w, int h, unsigned int color) {
  fl_draw_box(Fl_Boxtype(boxType), x, y, w, h, (Fl_Color)color);
}

void go_fltk_push_clip(int x, int y, int w, int h) {
    fl_push_clip(x, y, w, h);
}

void go_fltk_push_no_clip(void) {
    fl_push_no_clip();
}

void go_fltk_pop_clip(void) {
    fl_pop_clip();
}

void go_fltk_point(int x, int y) {
    fl_point(x, y);
}

void go_fltk_line_style(int style, int width, char *dashes) {
    fl_line_style(style, width, dashes);
}

void go_fltk_rect(int x, int y, int w, int h) {
    fl_rect(x, y, w, h);
}

void go_fltk_focus_rect(int x, int y, int w, int h) {
    fl_focus_rect(x, y, w, h);
}

void go_fltk_draw_arrow(int x, int y, int w, int h, int arr, int orient, unsigned int color) {
	Fl_Rect r{x, y, w, h};
	fl_draw_arrow(r, (Fl_Arrow_Type)arr, (Fl_Orientation)orient, color);
}

void go_fltk_rect_with_color(int x, int y, int w, int h, unsigned int c) {
    fl_rect(x, y, w, h, c);
}

void go_fltk_rectf(int x, int y, int w, int h) {
    fl_rectf(x, y, w, h);
}

void go_fltk_rectf_with_color(int x, int y, int w, int h, unsigned int c) {
    fl_rectf(x, y, w, h, c);
}

void go_fltk_line(int x, int y, int x1, int y1) {
    fl_line(x, y, x1, y1);
}

void go_fltk_line2(int x, int y, int x1, int y1, int x2, int y2) {
    fl_line(x, y, x1, y1, x2, y2);
}

void go_fltk_loop(int x, int y, int x1, int y1, int x2, int y2) {
    fl_loop(x, y, x1, y1, x2, y2);
}

void go_fltk_loop2(int x, int y, int x1, int y1, int x2, int y2, int x3, int y3) {
    fl_loop(x, y, x1, y1, x2, y2, x3, y3);
}

void go_fltk_polygon(int x, int y, int x1, int y1, int x2, int y2) {
    fl_polygon(x, y, x1, y1, x2, y2);
}

void go_fltk_polygon2(int x, int y, int x1, int y1, int x2, int y2, int x3, int y3) {
    fl_polygon(x, y, x1, y1, x2, y2, x3, y3);
}

void go_fltk_xyline(int x, int y, int x1) {
    fl_xyline(x, y, x1);
}

void go_fltk_xyline2(int x, int y, int x1, int y2) {
    fl_xyline(x, y, x1, y2);
}

void go_fltk_xyline3(int x, int y, int x1, int y2, int x3) {
    fl_xyline(x, y, x1, y2, x3);
}

void go_fltk_yxline(int x, int y, int y1) {
    fl_yxline(x, y, y1);
}

void go_fltk_yxline2(int x, int y, int y1, int x2) {
    fl_yxline(x, y, y1, x2);
}

void go_fltk_yxline3(int x, int y, int y1, int x2, int y3) {
    fl_yxline(x, y, y1, x2, y3);
}

void go_fltk_arc(int x, int y, int w, int h, double a1, double a2) {
    fl_arc(x, y, w, h, a1, a2);
}

void go_fltk_pie(int x, int y, int w, int h, double a1, double a2) {
    fl_pie(x, y, w, h, a1, a2);
}

void go_fltk_arc2(double x, double y, double r, double start, double end) {
    fl_arc(x, y, r, start, end);
}

void go_fltk_circle(double x, double y, double r) {
    fl_circle(x, y, r);
}

void go_fltk_text_extents(const char *txt, int *dx, int *dy, int *w, int *h) {
    return fl_text_extents(txt, *dx, *dy, *w, *h);
}

void go_fltk_draw2(int angle, const char *str, int x, int y) {
    fl_draw(angle, str, x, y);
}

void go_fltk_rtl_draw(const char *str, int n, int x, int y) {
    fl_rtl_draw(str, n, x, y);
}

void go_fltk_measure(const char *str, int *x, int *y, int draw_symbols) {
    fl_measure(str, *x, *y, draw_symbols);
}

void go_fltk_copy_offscreen(int x, int y, int w, int h, GOffscreen *pixmap, int srcx, int srcy) {
    fl_copy_offscreen(x, y, w, h, (Fl_Offscreen)pixmap, srcx, srcy);
}

GOffscreen *go_fltk_create_offscreen(int w, int h) {
    fl_open_display();
    return (GOffscreen *)fl_create_offscreen(w, h);
}

void go_fltk_begin_offscreen(GOffscreen *b) {
    fl_begin_offscreen((Fl_Offscreen)b);
}

void go_fltk_end_offscreen(void) {
    fl_end_offscreen();
}

void go_fltk_delete_offscreen(GOffscreen *bitmap) {
    fl_delete_offscreen((Fl_Offscreen)bitmap);
}

void go_fltk_rescale_offscreen(GOffscreen **ctx) {
    fl_rescale_offscreen(*(Fl_Offscreen *)ctx);
}

void go_fltk_draw_check(int x, int y, int w, int h, unsigned int col) {
    fl_draw_check(Fl_Rect(x, y, w, h), (Fl_Color)col);
}
