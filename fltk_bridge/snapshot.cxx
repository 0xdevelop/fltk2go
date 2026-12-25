#include "snapshot.h"

#include <cstddef>
#include <cstdlib>

#include <FL/Fl.H>
#include <FL/Fl_Image_Surface.H>
#include <FL/Fl_RGB_Image.H>
#include <FL/Fl_Window.H>
#include <FL/fl_draw.H>

// FLTK draws nothing for an invisible widget, and leaves out the children of a
// window that was never shown.
static void draw_widget(Fl_Image_Surface *surface, Fl_Widget *widget, int x, int y) {
  Fl_Window *window = widget->as_window();
  if (window && !window->shown()) {
    fl_color(window->color());
    fl_rectf(x, y, window->w(), window->h());
    for (int i = 0; i < window->children(); i++) {
      Fl_Widget *child = window->child(i);
      if (child->visible()) draw_widget(surface, child, x + child->x(), y + child->y());
    }
    return;
  }
  const bool hidden = !widget->visible();
  if (hidden) widget->set_visible();
  surface->draw(widget, x, y);
  if (hidden) widget->clear_visible();
}

unsigned char *go_fltk_Widget_capture(Fl_Widget *widget, int *width, int *height) {
  if (widget->w() <= 0 || widget->h() <= 0) return nullptr;
  Fl::screen_count();  // Opens the display if nothing has done so yet.

  Fl_Image_Surface *surface = new Fl_Image_Surface(widget->w(), widget->h(), 1);
  Fl_Surface_Device::push_current(surface);
  // Widgets that do not paint their own background show the parent's color.
  fl_color(widget->as_window() || !widget->parent() ? widget->color() : widget->parent()->color());
  fl_rectf(0, 0, widget->w(), widget->h());
  draw_widget(surface, widget, 0, 0);
  Fl_RGB_Image *image = surface->image();
  Fl_Surface_Device::pop_current();
  delete surface;
  if (!image) return nullptr;

  const int w = image->data_w();
  const int h = image->data_h();
  const int depth = image->d();
  const int stride = image->ld() ? image->ld() : w * depth;
  unsigned char *pixels = nullptr;
  if (w > 0 && h > 0 && depth >= 3) pixels = static_cast<unsigned char *>(malloc(static_cast<size_t>(w) * h * 4));
  if (pixels) {
    const unsigned char *source = reinterpret_cast<const unsigned char *>(image->data()[0]);
    unsigned char *out = pixels;
    for (int y = 0; y < h; y++) {
      const unsigned char *in = source + static_cast<size_t>(y) * stride;
      for (int x = 0; x < w; x++, in += depth, out += 4) {
        out[0] = in[0];
        out[1] = in[1];
        out[2] = in[2];
        out[3] = 255;
      }
    }
    *width = w;
    *height = h;
  }
  delete image;
  return pixels;
}

Fl_Widget *go_fltk_Widget_top_window(Fl_Widget *widget) {
  return widget->as_window() && !widget->parent() ? widget : widget->top_window();
}
