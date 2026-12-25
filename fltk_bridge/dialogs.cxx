#include "dialogs.h"

#include <FL/Fl.H>
#include <FL/Fl_Button.H>
#include <FL/Fl_Color_Chooser.H>
#include <FL/Fl_Window.H>
#include <FL/fl_ask.H>

#include <cstring>
#include <string>


void go_fltk_message_box(const char *title, const char* message) {
  fl_message_title(title);
  fl_message("%s", message);
}

int go_fltk_choice_dialog(const char* message, const char* option0, const char* option1, const char* option2) {
  return fl_choice("%s", option0, option1, option2, message);
}

int go_fltk_titled_choice_dialog(const char* title, const char* message, const char* option0, const char* option1, const char* option2) {
  fl_message_title(title);
  return fl_choice("%s", option0, option1, option2, message);
}

char* go_fltk_input_dialog(const char* title, const char* message, const char* initial, int secret) {
  if (*title) fl_message_title(title);
  const char* text = secret ? fl_password("%s", initial, message) : fl_input("%s", initial, message);
  return text ? strdup(text) : nullptr;
}

int go_fltk_color_dialog(const char* title, unsigned char* r, unsigned char* g, unsigned char* b) {
  return fl_color_chooser(title, *r, *g, *b, 1);
}

static Fl_Button* find_button(Fl_Group* group, const char* label) {
  for (int i = 0; i < group->children(); i++) {
    Fl_Widget* child = group->child(i);
    if (!child->visible()) continue;
    if (Fl_Group* nested = child->as_group()) {
      if (Fl_Button* found = find_button(nested, label)) return found;
    } else if (dynamic_cast<Fl_Button*>(child) && child->label() && strcmp(child->label(), label) == 0) {
      return static_cast<Fl_Button*>(child);
    }
  }
  return nullptr;
}

static void collect_buttons(Fl_Group* group, std::string& labels) {
  for (int i = 0; i < group->children(); i++) {
    Fl_Widget* child = group->child(i);
    if (!child->visible()) continue;
    if (Fl_Group* nested = child->as_group()) {
      collect_buttons(nested, labels);
    } else if (dynamic_cast<Fl_Button*>(child) && child->label() && *child->label()) {
      labels += '\n';
      labels += child->label();
    }
  }
}

char* go_fltk_modal_info(void) {
  Fl_Window* window = Fl::modal();
  if (!window) return nullptr;
  std::string info = window->label() ? window->label() : "";
  for (char& c : info) if (c == '\n') c = ' ';
  collect_buttons(window, info);
  return strdup(info.c_str());
}

int go_fltk_press_modal_button(const char* label) {
  Fl_Window* window = Fl::modal();
  Fl_Button* button = window ? find_button(window, label) : nullptr;
  if (!button || !button->active_r()) return 0;
  button->do_callback();
  return 1;
}

int go_fltk_close_modal(void) {
  Fl_Window* window = Fl::modal();
  if (!window) return 0;
  window->do_callback();
  return 1;
}
