#pragma once

#ifdef __cplusplus
extern "C" {
#endif

// Replaces the standard raised, sunken and round boxes with flat rounded ones.
extern void go_fltk_flat_boxes_install(int radius, unsigned int border);
// Puts back the boxes that were in use before the first install.
extern void go_fltk_flat_boxes_uninstall(void);
extern int go_fltk_flat_boxes_installed(void);
extern void go_fltk_redraw_all(void);

#ifdef __cplusplus
}
#endif
