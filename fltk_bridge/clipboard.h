#pragma once

#ifdef __cplusplus
extern "C" {
#endif

extern int go_fltk_clipboard_has_text(void);
// Asks for the clipboard text. _go_clipboardHandler receives it, at once or
// from the event loop, depending on the platform.
extern void go_fltk_clipboard_request_text(void);

#ifdef __cplusplus
}
#endif
