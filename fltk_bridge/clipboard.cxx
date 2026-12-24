#include "clipboard.h"

#include <FL/Fl.H>
#include <FL/Fl_Group.H>

#include "_cgo_export.h"

// FLTK delivers clipboard contents to a widget. This one is never shown.
class ClipboardReceiver : public Fl_Widget {
public:
  ClipboardReceiver() : Fl_Widget(0, 0, 0, 0) {}
  void draw() override {}
  int handle(int event) override {
    if (event != FL_PASTE) return 0;
    _go_clipboardHandler(const_cast<char *>(Fl::event_text()), Fl::event_length());
    return 1;
  }
};

int go_fltk_clipboard_has_text(void) { return Fl::clipboard_contains(Fl::clipboard_plain_text); }

void go_fltk_clipboard_request_text(void) {
  static ClipboardReceiver *receiver = [] {
    Fl_Group *current = Fl_Group::current();
    Fl_Group::current(nullptr);
    auto *created = new ClipboardReceiver();
    Fl_Group::current(current);
    return created;
  }();
  Fl::paste(*receiver, 1, Fl::clipboard_plain_text);
}
