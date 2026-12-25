#pragma once
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

  typedef struct GPlot GPlot;

  extern GPlot* go_fltk_new_Plot(int x, int y, int w, int h);
  extern void go_fltk_Plot_set_kind(GPlot* p, int kind);
  extern void go_fltk_Plot_set_colors(GPlot* p, unsigned int text, unsigned int secondary, unsigned int grid);
  extern void go_fltk_Plot_set_range(GPlot* p, int fixed, double low, double high);
  extern void go_fltk_Plot_clear(GPlot* p);
  extern void go_fltk_Plot_add_category(GPlot* p, const char* name, unsigned int color);
  extern void go_fltk_Plot_add_series(GPlot* p, const char* name, unsigned int color, const double* values, int count);
  extern int go_fltk_Plot_index_at(GPlot* p, int x, int y);

#ifdef __cplusplus
}
#endif
