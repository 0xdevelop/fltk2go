#pragma once

#ifdef __cplusplus
extern "C" {
#endif

  extern void go_fltk_message_box(const char *title, const char* message);

  extern int go_fltk_choice_dialog(const char* message, const char* option0, const char* option1, const char* option2);

  extern int go_fltk_titled_choice_dialog(const char* title, const char* message, const char* option0, const char* option1, const char* option2);

  // Return a copy to release with free, or null if the user cancelled.
  extern char* go_fltk_input_dialog(const char* title, const char* message, const char* initial, int secret);
  // Returns 0 if the user cancelled.
  extern int go_fltk_color_dialog(const char* title, unsigned char* r, unsigned char* g, unsigned char* b);
  // Presses the button with the given label in the open modal dialog.
  extern char* go_fltk_modal_info(void);
  extern int go_fltk_press_modal_button(const char* label);
  extern int go_fltk_close_modal(void);

#ifdef __cplusplus
}
#endif
