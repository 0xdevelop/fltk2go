#include "plot.h"

#include <FL/Fl.H>
#include <FL/Fl_Widget.H>
#include <FL/fl_draw.H>

#include <algorithm>
#include <cmath>
#include <cstdio>
#include <string>
#include <vector>

#include "event_handler.h"

// Draws bar, line, area and donut charts. Layout, drawing and hover all happen
// here, so moving the mouse never calls into Go.
class Plot : public Fl_Widget {
public:
  enum Kind { BAR, LINE, AREA, DONUT };
  struct Category { std::string name; Fl_Color color; };
  struct Series { std::string name; Fl_Color color; std::vector<double> values; };

  Plot(int x, int y, int w, int h) : Fl_Widget(x, y, w, h) {}

  Kind kind = BAR;
  std::vector<Category> categories;
  std::vector<Series> series;
  Fl_Color text = FL_FOREGROUND_COLOR, secondary = FL_FOREGROUND_COLOR, grid = FL_GRAY0 + 20;
  bool fixed_range = false;
  double fixed_low = 0, fixed_high = 1;

  // Index of the category at a window position, or -1.
  int index_at(int px, int py) const {
    const int count = (int)categories.size();
    if (count == 0) return -1;
    const Area a = area();
    if (kind == DONUT) {
      const double dx = px - a.cx, dy = a.cy - py;
      const double distance = std::sqrt(dx * dx + dy * dy);
      if (distance > a.radius || distance < a.radius * HOLE) return -1;
      double turn = 90 - std::atan2(dy, dx) * 180 / PI;  // Clockwise from the top.
      if (turn < 0) turn += 360;
      const double total = donut_total();
      if (total <= 0) return -1;
      double end = 0;
      for (int i = 0; i < count; i++) {
        end += donut_value(i) / total * 360;
        if (turn < end) return i;
      }
      return -1;
    }
    if (px < a.x || px >= a.x + a.w || py < a.y || py >= a.y + a.h || a.w <= 0) return -1;
    return std::min(count - 1, (px - a.x) * count / a.w);
  }

protected:
  int handle(int event) override {
    int hover = m_hover;
    switch (event) {
      case FL_ENTER:
      case FL_MOVE: hover = index_at(Fl::event_x(), Fl::event_y()); break;
      case FL_LEAVE:
      case FL_HIDE: hover = -1; break;
      default: return Fl_Widget::handle(event);
    }
    if (hover != m_hover) {
      m_hover = hover;
      redraw();
    }
    return 1;
  }

  void draw() override {
    fl_push_clip(x(), y(), w(), h());
    fl_rectf(x(), y(), w(), h(), color());
    if (m_hover >= (int)categories.size()) m_hover = -1;
    fl_font(FL_HELVETICA, FONT_SIZE);
    if (kind == DONUT) draw_donut(); else draw_axes_chart();
    fl_line_style(0);
    if (m_hover >= 0) draw_tooltip();
    fl_pop_clip();
  }

private:
  static constexpr double PI = 3.14159265358979323846;
  static constexpr double HOLE = 0.6;
  static const int FONT_SIZE = 12, LINE_HEIGHT = 18, PADDING = 8;

  struct Area { int x, y, w, h; double cx, cy, radius; };
  struct Scale { double low, high, step; };

  int m_hover = -1;

  static int text_width(const std::string& s) {
    fl_font(FL_HELVETICA, FONT_SIZE);
    return (int)std::ceil(fl_width(s.c_str(), (int)s.size()));
  }

  static void draw_text(const std::string& s, int x, int y, int w, int h, Fl_Align align) {
    fl_draw(s.c_str(), x, y, w, h, align | FL_ALIGN_CLIP, nullptr, 0);
  }

  static std::string exact(double value) {
    char buffer[40];
    snprintf(buffer, sizeof buffer, "%.10g", value);
    return buffer;
  }

  // Tick labels share one style: compact if the axis reaches 10000.
  static std::string tick(double value, const Scale& scale) {
    const double reach = std::max(std::fabs(scale.low), std::fabs(scale.high));
    double unit = 1;
    const char* suffix = "";
    if (reach >= 1e9) { unit = 1e9; suffix = "B"; }
    else if (reach >= 1e6) { unit = 1e6; suffix = "M"; }
    else if (reach >= 1e4) { unit = 1e3; suffix = "K"; }
    if (std::fabs(value) < scale.step / 1e6) return "0";
    const int digits = std::min(9, std::max(0, (int)std::ceil(-std::log10(scale.step / unit) - 1e-9)));
    char buffer[64];
    snprintf(buffer, sizeof buffer, "%.*f%s", digits, value / unit, suffix);
    return buffer;
  }

  double donut_value(int i) const {
    if (series.empty() || i >= (int)series[0].values.size()) return 0;
    const double v = series[0].values[i];
    return std::isfinite(v) && v > 0 ? v : 0;
  }

  double donut_total() const {
    double total = 0;
    for (int i = 0; i < (int)categories.size(); i++) total += donut_value(i);
    return total;
  }

  Scale scale() const {
    double low = 0, high = 0;
    bool any = false;
    if (fixed_range) {
      low = fixed_low;
      high = fixed_high;
    } else {
      for (const Series& s : series) {
        for (double v : s.values) {
          if (!std::isfinite(v)) continue;
          low = any ? std::min(low, v) : v;
          high = any ? std::max(high, v) : v;
          any = true;
        }
      }
      // Lengths and filled areas are only comparable from zero.
      if (kind != LINE || !any) {
        low = std::min(low, 0.0);
        high = std::max(high, 0.0);
      }
    }
    if (!(high > low)) high = low + (low == 0 ? 1 : std::fabs(low));
    const double rough = (high - low) / std::max(1, h() / 56);
    const double power = std::pow(10, std::floor(std::log10(rough)));
    const double fraction = rough / power;
    const double step = power * (fraction <= 1 ? 1 : fraction <= 2 ? 2 : fraction <= 5 ? 5 : 10);
    if (!fixed_range) {
      low = std::floor(low / step + 1e-9) * step;
      high = std::ceil(high / step - 1e-9) * step;
    }
    return {low, high, step};
  }

  int axis_width(const Scale& s) const {
    int width = 0;
    for (double v = std::ceil(s.low / s.step - 1e-9) * s.step; v <= s.high + s.step / 1e6; v += s.step)
      width = std::max(width, text_width(tick(v, s)));
    return width + PADDING;
  }

  bool has_legend() const { return kind != DONUT && series.size() > 1; }

  Area area() const {
    Area a{x() + PADDING, y() + PADDING, w() - 2 * PADDING, h() - 2 * PADDING, 0, 0, 0};
    if (kind == DONUT) {
      a.radius = std::max(0, std::min(a.w / (categories.empty() ? 1 : 2), a.h)) / 2.0;
      a.cx = a.x + a.radius;
      a.cy = a.y + a.h / 2.0;
      return a;
    }
    const int left = axis_width(scale());
    a.x += left;
    a.w -= left;
    const int top = has_legend() ? LINE_HEIGHT + PADDING : FONT_SIZE / 2;
    a.y += top;
    a.h -= top + LINE_HEIGHT;
    return a;
  }

  void draw_key(int left, int top, Fl_Color c) const {
    fl_color(c);
    fl_pie(left, top + (LINE_HEIGHT - 8) / 2, 8, 8, 0, 360);
  }

  void draw_axes_chart() const {
    const Scale s = scale();
    const Area a = area();
    if (a.w < 10 || a.h < 10) return;
    auto to_y = [&](double v) {
      const double part = std::min(1.0, std::max(0.0, (v - s.low) / (s.high - s.low)));
      return a.y + a.h - part * a.h;
    };

    for (double v = std::ceil(s.low / s.step - 1e-9) * s.step; v <= s.high + s.step / 1e6; v += s.step) {
      const int py = (int)std::lround(to_y(v));
      fl_color(grid);
      fl_xyline(a.x, py, a.x + a.w - 1);
      fl_color(secondary);
      draw_text(tick(v, s), x(), py - LINE_HEIGHT / 2, a.x - x() - PADDING, LINE_HEIGHT, FL_ALIGN_RIGHT | FL_ALIGN_INSIDE);
    }

    const int count = (int)categories.size();
    if (count == 0) return;
    const double band = (double)a.w / count;
    int widest = 0;
    for (const Category& c : categories) widest = std::max(widest, text_width(c.name));
    const int every = std::max(1, (int)std::ceil((widest + PADDING) / band));
    fl_color(secondary);
    for (int i = 0; i < count; i += every) {
      const int width = (int)(band * every);
      const int center = (int)(a.x + band * (i + 0.5));
      draw_text(categories[i].name, center - width / 2, a.y + a.h + 2, width, LINE_HEIGHT, FL_ALIGN_CENTER | FL_ALIGN_INSIDE);
    }

    if (has_legend()) {
      int left = a.x;
      for (const Series& one : series) {
        const int width = text_width(one.name);
        draw_key(left, y() + PADDING, one.color);
        fl_color(text);
        draw_text(one.name, left + 14, y() + PADDING, width + 2, LINE_HEIGHT, FL_ALIGN_LEFT | FL_ALIGN_INSIDE);
        left += width + 14 + 2 * PADDING;
      }
    }

    fl_push_clip(a.x, a.y - 6, a.w, a.h + 12);
    if (kind == BAR) {
      draw_bars(a, band, to_y);
    } else {
      if (m_hover >= 0) {
        fl_color(secondary);
        fl_yxline((int)(a.x + band * (m_hover + 0.5)), a.y, a.y + a.h);
      }
      for (const Series& one : series) draw_line(one, a, band, to_y);
    }
    fl_pop_clip();
  }

  template <class ToY>
  void draw_bars(const Area& a, double band, ToY to_y) const {
    const int groups = std::max<int>(1, (int)series.size());
    const int gap = 2;
    const int width = std::max(1, std::min(24, (int)(band * 0.7 / groups) - gap));
    const int base = (int)std::lround(to_y(0));
    for (int g = 0; g < (int)series.size(); g++) {
      const std::vector<double>& values = series[g].values;
      for (int i = 0; i < (int)categories.size() && i < (int)values.size(); i++) {
        if (!std::isfinite(values[i])) continue;
        const int left = (int)(a.x + band * (i + 0.5) - (width + gap) * groups / 2.0 + g * (width + gap) + gap / 2);
        const int end = (int)std::lround(to_y(values[i]));
        const int height = std::abs(base - end);
        if (height == 0) continue;
        fl_color(m_hover >= 0 && m_hover != i ? fl_color_average(series[g].color, color(), 0.55f) : series[g].color);
        const int radius = std::min(4, std::min(height, width / 2));
        const int top = std::min(base, end);
        if (radius >= 2) {
          // Round the data end only.
          fl_rounded_rectf(left, top, width, height, radius);
          if (end < base) fl_rectf(left, top + radius, width, height - radius);
          else fl_rectf(left, top, width, height - radius);
        } else {
          fl_rectf(left, top, width, height);
        }
      }
    }
  }

  template <class ToY>
  void draw_line(const Series& one, const Area& a, double band, ToY to_y) const {
    const int count = std::min((int)categories.size(), (int)one.values.size());
    auto px = [&](int i) { return a.x + band * (i + 0.5); };
    // A missing value ends the line; the next value starts a new one.
    for (int start = 0; start < count; start++) {
      if (!std::isfinite(one.values[start])) continue;
      int end = start;
      while (end + 1 < count && std::isfinite(one.values[end + 1])) end++;
      if (kind == AREA) {
        const double base = to_y(0);
        fl_color(fl_color_average(one.color, color(), 0.15f));
        // One polygon: separate pieces leave visible seams when smoothed.
        fl_begin_complex_polygon();
        fl_vertex(px(start), base);
        for (int i = start; i <= end; i++) fl_vertex(px(i), to_y(one.values[i]));
        fl_vertex(px(end), base);
        fl_end_complex_polygon();
      }
      fl_color(one.color);
      fl_line_style(FL_SOLID | FL_CAP_ROUND | FL_JOIN_ROUND, 2);
      fl_begin_line();
      for (int i = start; i <= end; i++) fl_vertex(px(i), to_y(one.values[i]));
      fl_end_line();
      fl_line_style(0);
      if (start == end) draw_marker(px(start), to_y(one.values[start]), one.color);
      start = end;
    }
    if (m_hover >= 0 && m_hover < count && std::isfinite(one.values[m_hover]))
      draw_marker(px(m_hover), to_y(one.values[m_hover]), one.color);
  }

  void draw_marker(double cx, double cy, Fl_Color c) const {
    fl_color(color());
    fl_pie((int)std::lround(cx) - 6, (int)std::lround(cy) - 6, 12, 12, 0, 360);
    fl_color(c);
    fl_pie((int)std::lround(cx) - 4, (int)std::lround(cy) - 4, 8, 8, 0, 360);
  }

  void draw_donut() const {
    const Area a = area();
    const double total = donut_total();
    if (a.radius < 8) return;
    const int left = (int)(a.cx - a.radius), top = (int)(a.cy - a.radius), size = (int)(2 * a.radius);
    if (total <= 0) {
      fl_color(grid);
      fl_pie(left, top, size, size, 0, 360);
    }
    double from = 90;
    int visible = 0;
    for (int i = 0; total > 0 && i < (int)categories.size(); i++) {
      const double sweep = donut_value(i) / total * 360;
      if (sweep <= 0) continue;
      visible++;
      const Fl_Color c = categories[i].color;
      fl_color(m_hover >= 0 && m_hover != i ? fl_color_average(c, color(), 0.55f) : c);
      fl_pie(left, top, size, size, from - sweep, from);
      from -= sweep;
    }
    fl_color(color());
    if (visible > 1) {
      fl_line_style(FL_SOLID, 2);
      double angle = 90;
      for (int i = 0; i < (int)categories.size(); i++) {
        const double sweep = donut_value(i) / total * 360;
        if (sweep <= 0) continue;
        fl_line((int)a.cx, (int)a.cy, (int)std::lround(a.cx + (a.radius + 1) * std::cos(angle * PI / 180)),
                (int)std::lround(a.cy - (a.radius + 1) * std::sin(angle * PI / 180)));
        angle -= sweep;
      }
      fl_line_style(0);
    }
    const int hole = (int)(size * HOLE);
    fl_pie((int)(a.cx - hole / 2.0), (int)(a.cy - hole / 2.0), hole, hole, 0, 360);

    // Names and shares stand next to the ring, so color is never the only key.
    const int key = left + size + 2 * PADDING;
    int row = std::max(a.y, (int)(a.cy - categories.size() * LINE_HEIGHT / 2.0));
    for (int i = 0; i < (int)categories.size() && row + LINE_HEIGHT <= a.y + a.h; i++, row += LINE_HEIGHT) {
      char share[16];
      snprintf(share, sizeof share, "%.0f%%", total > 0 ? donut_value(i) / total * 100 : 0);
      draw_key(key, row, categories[i].color);
      fl_color(secondary);
      draw_text(share, key + 14, row, 36, LINE_HEIGHT, FL_ALIGN_RIGHT | FL_ALIGN_INSIDE);
      fl_color(text);
      draw_text(categories[i].name, key + 58, row, a.x + a.w - key - 58, LINE_HEIGHT, FL_ALIGN_LEFT | FL_ALIGN_INSIDE);
    }
  }

  void draw_tooltip() const {
    struct Row { Fl_Color color; std::string name, value; };
    std::vector<Row> rows;
    if (kind == DONUT) {
      rows.push_back({categories[m_hover].color, categories[m_hover].name, exact(donut_value(m_hover))});
    } else {
      for (const Series& s : series) {
        const bool known = m_hover < (int)s.values.size() && std::isfinite(s.values[m_hover]);
        rows.push_back({s.color, s.name, known ? exact(s.values[m_hover]) : "-"});
      }
    }
    if (rows.empty()) return;
    const std::string title = kind == DONUT ? "" : categories[m_hover].name;
    int names = 0, values = 0;
    for (const Row& r : rows) {
      names = std::max(names, text_width(r.name));
      values = std::max(values, text_width(r.value));
    }
    const int width = std::max(names + values + 14 + 2 * PADDING, text_width(title)) + 2 * PADDING;
    const int height = ((int)rows.size() + !title.empty()) * LINE_HEIGHT + PADDING;
    int left = Fl::event_x() + 14, top = Fl::event_y() - height / 2;
    if (left + width > x() + w()) left = Fl::event_x() - 14 - width;
    left = std::max(x(), left);
    top = std::max(y(), std::min(top, y() + h() - height));
    fl_rectf(left, top, width, height, color());
    fl_color(secondary);
    fl_rect(left, top, width, height);
    int row = top + PADDING / 2;
    if (!title.empty()) {
      fl_color(secondary);
      draw_text(title, left + PADDING, row, width - 2 * PADDING, LINE_HEIGHT, FL_ALIGN_LEFT | FL_ALIGN_INSIDE);
      row += LINE_HEIGHT;
    }
    for (const Row& r : rows) {
      draw_key(left + PADDING, row, r.color);
      fl_color(text);
      draw_text(r.name, left + PADDING + 14, row, names + 2, LINE_HEIGHT, FL_ALIGN_LEFT | FL_ALIGN_INSIDE);
      draw_text(r.value, left + PADDING, row, width - 2 * PADDING, LINE_HEIGHT, FL_ALIGN_RIGHT | FL_ALIGN_INSIDE);
      row += LINE_HEIGHT;
    }
  }
};

class GPlot : public EventHandler<Plot> {
public:
  GPlot(int x, int y, int w, int h) : EventHandler<Plot>(x, y, w, h) {}
};

GPlot* go_fltk_new_Plot(int x, int y, int w, int h) { return new GPlot(x, y, w, h); }

void go_fltk_Plot_set_kind(GPlot* p, int kind) {
  p->kind = (Plot::Kind)kind;
  p->redraw();
}

void go_fltk_Plot_set_colors(GPlot* p, unsigned int text, unsigned int secondary, unsigned int grid) {
  p->text = text;
  p->secondary = secondary;
  p->grid = grid;
  p->redraw();
}

void go_fltk_Plot_set_range(GPlot* p, int fixed, double low, double high) {
  p->fixed_range = fixed != 0;
  p->fixed_low = low;
  p->fixed_high = high;
  p->redraw();
}

void go_fltk_Plot_clear(GPlot* p) {
  p->categories.clear();
  p->series.clear();
  p->redraw();
}

void go_fltk_Plot_add_category(GPlot* p, const char* name, unsigned int color) {
  p->categories.push_back({name, color});
  p->redraw();
}

void go_fltk_Plot_add_series(GPlot* p, const char* name, unsigned int color, const double* values, int count) {
  p->series.push_back({name, color, count > 0 ? std::vector<double>(values, values + count) : std::vector<double>()});
  p->redraw();
}

int go_fltk_Plot_index_at(GPlot* p, int x, int y) { return p->index_at(x, y); }
