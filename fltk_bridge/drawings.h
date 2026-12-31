#pragma once

#ifdef __cplusplus
extern "C" {
#endif

  typedef struct GOffscreen GOffscreen;
  
  extern void go_fltk_color(unsigned int color);
  extern void go_fltk_set_draw_font(int font, int size);
  extern int go_fltk_draw_font();
  extern int go_fltk_draw_font_size();   
  extern void go_fltk_draw(const char* text, int x, int y, int w, int h, unsigned int align);
  extern void go_fltk_draw_box(int boxType, int x, int y, int w, int h, unsigned int color);
  extern void go_fltk_push_clip(int x, int y, int w, int h);
  extern void go_fltk_push_no_clip(void);
  extern void go_fltk_pop_clip(void);
  extern void go_fltk_point(int x, int y);
  extern void go_fltk_line_style(int style, int width, char *dashes);
  extern void go_fltk_rect(int x, int y, int w, int h);
  extern void go_fltk_focus_rect(int x, int y, int w, int h);
  extern void go_fltk_rect_with_color(int x, int y, int w, int h, unsigned int c);
  extern void go_fltk_rectf(int x, int y, int w, int h);
  extern void go_fltk_rectf_with_color(int x, int y, int w, int h, unsigned int c);
  extern void go_fltk_draw_arrow(int x, int y, int w, int h, int arr, int orient, unsigned int color);
  extern void go_fltk_line(int x, int y, int x1, int y1);
  extern void go_fltk_line2(int x, int y, int x1, int y1, int x2, int y2);
  extern void go_fltk_loop(int x, int y, int x1, int y1, int x2, int y2);
  extern void go_fltk_loop2(int x, int y, int x1, int y1, int x2, int y2, int x3, int y3);
  extern void go_fltk_polygon(int x, int y, int x1, int y1, int x2, int y2);
  extern void go_fltk_polygon2(int x, int y, int x1, int y1, int x2, int y2, int x3, int y3);
  extern void go_fltk_xyline(int x, int y, int x1);
  extern void go_fltk_xyline2(int x, int y, int x1, int y2);
  extern void go_fltk_xyline3(int x, int y, int x1, int y2, int x3);
  extern void go_fltk_yxline(int x, int y, int y1);
  extern void go_fltk_yxline2(int x, int y, int y1, int x2);
  extern void go_fltk_yxline3(int x, int y, int y1, int x2, int y3);
  extern void go_fltk_arc(int x, int y, int w, int h, double a1, double a2);
  extern void go_fltk_pie(int x, int y, int w, int h, double a1, double a2);
  extern void go_fltk_arc2(double x, double y, double r, double start, double end);
  extern void go_fltk_circle(double x, double y, double r);
  extern void go_fltk_end_offscreen(void);
  extern void go_fltk_text_extents(const char *, int *dx, int *dy, int *w, int *h);
  extern void go_fltk_draw2(int angle, const char *str, int x, int y);
  extern void go_fltk_rtl_draw(const char *str, int n, int x, int y);
  extern void go_fltk_measure(const char *str, int *x, int *y, int draw_symbols);
  extern void go_fltk_copy_offscreen(int x, int y, int w, int h, GOffscreen *pixmap, int srcx, int srcy);
  extern GOffscreen *go_fltk_create_offscreen(int w, int h);
  extern void go_fltk_begin_offscreen(GOffscreen *b);
  extern void go_fltk_end_offscreen(void);
  extern void go_fltk_delete_offscreen(GOffscreen *bitmap);
  extern void go_fltk_rescale_offscreen(GOffscreen **ctx);
  extern void go_fltk_draw_check(int x, int y, int w, int h, unsigned int col);

#ifdef __cplusplus
}
#endif
