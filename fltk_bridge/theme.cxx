#include "theme.h"

#include <FL/Fl.H>
#include <FL/Enumerations.H>
#include <FL/fl_draw.H>

static int flat_radius = 6;
static Fl_Color flat_border = FL_DARK3;

static Fl_Color active(Fl_Color c) {
  return Fl::draw_box_active() ? c : fl_inactive(c);
}

// Neutral fills use the border color. Other fills get a darker shade of
// themselves, so an accent colored control is not outlined in gray.
static Fl_Color edge(Fl_Color c) {
  if (c < 256) {
    unsigned char r, g, b;
    Fl::get_color(c, r, g, b);
    const int high = r > g ? (r > b ? r : b) : (g > b ? g : b);
    const int low = r < g ? (r < b ? r : b) : (g < b ? g : b);
    if (high - low < 48) return flat_border;
  }
  return fl_color_average(c, FL_BLACK, 0.85f);
}

static int limit(int radius, int w, int h) {
  const int size = w < h ? w : h;
  // Small boxes, such as check marks, would look like radio buttons.
  const int most = radius > size ? size / 2 : size / 4;
  return radius < most ? radius : most;
}

static void frame(int x, int y, int w, int h, int radius, Fl_Color c) {
  if (w <= 0 || h <= 0) return;
  fl_color(active(edge(c)));
  fl_rounded_rect(x, y, w, h, limit(radius, w, h));
}

static void box(int x, int y, int w, int h, int radius, Fl_Color c) {
  if (w <= 0 || h <= 0) return;
  fl_color(active(c));
  fl_rounded_rectf(x, y, w, h, limit(radius, w, h));
  frame(x, y, w, h, radius, c);
}

static void flat_box(int x, int y, int w, int h, Fl_Color c) { box(x, y, w, h, flat_radius, c); }
static void flat_frame(int x, int y, int w, int h, Fl_Color c) { frame(x, y, w, h, flat_radius, c); }
static void pill_box(int x, int y, int w, int h, Fl_Color c) { box(x, y, w, h, w + h, c); }

struct FlatBox {
  Fl_Boxtype type;
  Fl_Box_Draw_F *draw;
  Fl_Box_Draw_F *previous;
  int dx, dy, dw, dh;
};

static FlatBox flat_boxes[] = {
    {FL_UP_BOX, flat_box},          {FL_DOWN_BOX, flat_box},
    {FL_UP_FRAME, flat_frame},      {FL_DOWN_FRAME, flat_frame},
    {FL_THIN_UP_BOX, flat_box},     {FL_THIN_DOWN_BOX, flat_box},
    {FL_THIN_UP_FRAME, flat_frame}, {FL_THIN_DOWN_FRAME, flat_frame},
    {FL_BORDER_BOX, flat_box},      {FL_BORDER_FRAME, flat_frame},
    {FL_ROUND_UP_BOX, pill_box},    {FL_ROUND_DOWN_BOX, pill_box},
};
static bool installed = false;

void go_fltk_flat_boxes_install(int radius, unsigned int border) {
  flat_radius = radius > 0 ? radius : 0;
  flat_border = static_cast<Fl_Color>(border);
  if (installed) return;
  for (FlatBox &b : flat_boxes) {
    b.previous = Fl::get_boxtype(b.type);
    b.dx = Fl::box_dx(b.type);
    b.dy = Fl::box_dy(b.type);
    b.dw = Fl::box_dw(b.type);
    b.dh = Fl::box_dh(b.type);
    Fl::set_boxtype(b.type, b.draw, 2, 2, 4, 4);
  }
  installed = true;
}

void go_fltk_flat_boxes_uninstall(void) {
  if (!installed) return;
  for (FlatBox &b : flat_boxes) Fl::set_boxtype(b.type, b.previous, b.dx, b.dy, b.dw, b.dh);
  installed = false;
}

int go_fltk_flat_boxes_installed(void) { return installed; }

void go_fltk_redraw_all(void) { Fl::redraw(); }
