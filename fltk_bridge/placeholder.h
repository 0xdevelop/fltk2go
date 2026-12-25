#pragma once

#include <FL/Fl_Input.H>
#include <FL/fl_draw.H>

#include <string>

class WidgetWithPlaceholder {
public:
  virtual ~WidgetWithPlaceholder() = default;
  virtual void set_placeholder(const char *text) = 0;
  virtual const char *placeholder_text() const = 0;
};

// Adds a hint to an input. It is drawn in place of the text while the input is
// empty. FLTK never draws a label inside an input, so a label cannot do this.
template <class BaseInput>
class PlaceholderInput : public BaseInput, public WidgetWithPlaceholder {
public:
  using BaseInput::BaseInput;

  void set_placeholder(const char *text) final {
    m_placeholder = text ? text : "";
    this->redraw();
  }
  const char *placeholder_text() const final { return m_placeholder.c_str(); }

protected:
  void draw() override {
    const bool show = this->size() == 0 && !m_placeholder.empty();
    // FLTK repaints only the text that changed and knows nothing of the hint.
    if (show || m_shown) this->clear_damage(FL_DAMAGE_ALL);
    m_shown = show;
    BaseInput::draw();
    if (!show) return;

    const int left = this->x() + Fl::box_dx(this->box()) + 3;
    const int top = this->y() + Fl::box_dy(this->box());
    const int width = this->w() - Fl::box_dw(this->box()) - 6;
    const int height = this->h() - Fl::box_dh(this->box());
    if (width <= 0 || height <= 0) return;
    const Fl_Color hint = fl_color_average(this->textcolor(), this->color(), 0.6f);
    fl_push_clip(left, top, width, height);
    fl_color(this->active_r() ? hint : fl_inactive(hint));
    fl_font(this->textfont(), this->textsize());
    fl_draw(m_placeholder.c_str(), left, top, width, height, FL_ALIGN_LEFT | FL_ALIGN_CLIP, nullptr, 0);
    fl_pop_clip();
  }

private:
  std::string m_placeholder;
  bool m_shown = false;
};
