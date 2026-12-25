#include "slider.h"

#include <FL/Fl_Slider.H>
#include <FL/Fl_Value_Slider.H>

#include <FL/Fl_Group.H>
#include <FL/fl_draw.H>

#include "event_handler.h"
#include "theme.h"

// Draws "nice" sliders as a thin track with a round knob while flat boxes are
// installed. The geometry matches Fl_Slider, which still handles the mouse.
class ThemedSlider : public Fl_Slider {
public:
  using Fl_Slider::Fl_Slider;

protected:
  void draw() override {
    const bool vertical = type() == FL_VERT_NICE_SLIDER;
    if (!go_fltk_flat_boxes_installed() || (!vertical && type() != FL_HOR_NICE_SLIDER)) {
      Fl_Slider::draw();
      return;
    }
    // The track covers only part of the widget, so clear the old knob first.
    const Fl_Widget *behind = parent();
    while (behind && behind->box() == FL_NO_BOX) behind = behind->parent();
    fl_rectf(x(), y(), w(), h(), behind ? behind->color() : FL_BACKGROUND_COLOR);

    const int left = x() + Fl::box_dx(box()), top = y() + Fl::box_dy(box());
    const int width = w() - Fl::box_dw(box()), height = h() - Fl::box_dh(box());
    const int length = vertical ? height : width, breadth = vertical ? width : height;
    const int minimum_size = breadth / 2 + 5;
    int size = static_cast<int>(slider_size() * length + .5);
    if (size < minimum_size) size = minimum_size;

    double position = maximum() == minimum() ? 0.5 : (value() - minimum()) / (maximum() - minimum());
    position = position < 0 ? 0 : position > 1 ? 1 : position;
    const int center = static_cast<int>(position * (length - size) + .5) + size / 2;
    const int knob = breadth < 18 ? breadth : 18;
    const int track = 4, across = (breadth - track) / 2, edge = (breadth - knob) / 2;

    auto part = [&](Fl_Color c, int from, int to, int offset, int thickness) {
      if (to <= from) return;
      fl_color(active_r() ? c : fl_inactive(c));
      const int radius = (to - from < thickness ? to - from : thickness) / 2;
      if (vertical) fl_rounded_rectf(left + offset, top + from, thickness, to - from, radius);
      else fl_rounded_rectf(left + from, top + offset, to - from, thickness, radius);
    };
    part(color(), 0, length, across, track);
    part(selection_color(), 0, center, across, track);
    part(selection_color(), center - knob / 2, center + knob / 2, edge, knob);
    const int ring = Fl::focus() == this ? 3 : 2;
    part(FL_WHITE, center - knob / 2 + ring, center + knob / 2 - ring, edge + ring, knob - 2 * ring);
    draw_label();
  }
};


class GSlider : public EventHandler<ThemedSlider> {
public:
  GSlider(int x, int y, int w, int h, const char* label)
    : EventHandler<ThemedSlider>(x, y, w, h, label) {}
};

GSlider* go_fltk_new_Slider(int x, int y, int w, int h, const char* label) {
  return new GSlider(x, y, w, h, label);
}

class GValue_Slider : public EventHandler<Fl_Value_Slider> {
public:
  GValue_Slider(int x, int y, int w, int h, const char* label)
    : EventHandler<Fl_Value_Slider>(x, y, w, h, label) {}
};

GValue_Slider* go_fltk_new_Value_Slider(int x, int y, int w, int h, const char* label) {
  return new GValue_Slider(x, y, w, h, label);
}

void go_fltk_Value_Slider_set_textfont(Fl_Value_Slider* slider, int font) {
  slider->textfont(font);
}

void go_fltk_Value_Slider_set_textsize(Fl_Value_Slider* slider, int size) {
  slider->textsize(size);
}

const unsigned char go_FL_VERT_SLIDER = FL_VERT_SLIDER;
const unsigned char go_FL_HOR_SLIDER = FL_HOR_SLIDER;
const unsigned char go_FL_VERT_FILL_SLIDER = FL_VERT_FILL_SLIDER;
const unsigned char go_FL_HOR_FILL_SLIDER = FL_HOR_FILL_SLIDER;
const unsigned char go_FL_VERT_NICE_SLIDER = FL_VERT_NICE_SLIDER;
const unsigned char go_FL_HOR_NICE_SLIDER = FL_HOR_NICE_SLIDER;
