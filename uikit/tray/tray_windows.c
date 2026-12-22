#include <windows.h>
#include <shellapi.h>
#include <stdlib.h>
#include <string.h>

extern void fltk2goTrayClick(int trayID);
extern void fltk2goTrayAction(int trayID, int itemID);

#define FLTK2GO_TRAY_MESSAGE (WM_APP + 41)
#define FLTK2GO_TRAY_LIMIT 16

typedef struct fltk2go_tray_slot {
  int used;
  int tray_id;
  HWND window;
  NOTIFYICONDATAW icon;
  HMENU menu;
  HMENU pending;
} fltk2go_tray_slot;

static fltk2go_tray_slot fltk2go_trays[FLTK2GO_TRAY_LIMIT];
static const wchar_t *fltk2go_class_name = L"Fltk2goTrayWindow";
static int fltk2go_class_registered;

static fltk2go_tray_slot *fltk2go_slot_by_id(int tray_id) {
  int index;
  for (index = 0; index < FLTK2GO_TRAY_LIMIT; index++) {
    if (fltk2go_trays[index].used && fltk2go_trays[index].tray_id == tray_id) {
      return &fltk2go_trays[index];
    }
  }
  return NULL;
}

static fltk2go_tray_slot *fltk2go_slot_by_window(HWND window) {
  int index;
  for (index = 0; index < FLTK2GO_TRAY_LIMIT; index++) {
    if (fltk2go_trays[index].used && fltk2go_trays[index].window == window) {
      return &fltk2go_trays[index];
    }
  }
  return NULL;
}

static int fltk2go_utf8_to_wide(const char *input, wchar_t *output, int length) {
  int written;
  if (output == NULL || length <= 0) {
    return 0;
  }
  if (input == NULL) {
    output[0] = 0;
    return 1;
  }
  written = MultiByteToWideChar(CP_UTF8, MB_ERR_INVALID_CHARS, input, -1, output, length);
  if (written <= 0) {
    output[0] = 0;
    return 0;
  }
  return 1;
}

static HICON fltk2go_icon_from_pixels(int width, int height, const unsigned char *pixels) {
  BITMAPV5HEADER header;
  HDC dc;
  HBITMAP color;
  HBITMAP mask;
  ICONINFO info;
  HICON icon;
  void *bits = NULL;
  ZeroMemory(&header, sizeof(header));
  header.bV5Size = sizeof(header);
  header.bV5Width = width;
  header.bV5Height = -height;
  header.bV5Planes = 1;
  header.bV5BitCount = 32;
  header.bV5Compression = BI_BITFIELDS;
  header.bV5RedMask = 0x00FF0000;
  header.bV5GreenMask = 0x0000FF00;
  header.bV5BlueMask = 0x000000FF;
  header.bV5AlphaMask = 0xFF000000;
  dc = GetDC(NULL);
  color = CreateDIBSection(dc, (BITMAPINFO *)&header, DIB_RGB_COLORS, &bits, NULL, 0);
  ReleaseDC(NULL, dc);
  if (color == NULL || bits == NULL) {
    if (color != NULL) {
      DeleteObject(color);
    }
    return NULL;
  }
  memcpy(bits, pixels, (size_t)width * (size_t)height * 4);
  mask = CreateBitmap(width, height, 1, 1, NULL);
  if (mask == NULL) {
    DeleteObject(color);
    return NULL;
  }
  ZeroMemory(&info, sizeof(info));
  info.fIcon = TRUE;
  info.hbmColor = color;
  info.hbmMask = mask;
  icon = CreateIconIndirect(&info);
  DeleteObject(color);
  DeleteObject(mask);
  return icon;
}

static void fltk2go_show_menu(fltk2go_tray_slot *slot) {
  POINT point;
  UINT command;
  HWND window;
  int tray_id;
  if (slot == NULL || slot->menu == NULL) {
    return;
  }
  window = slot->window;
  tray_id = slot->tray_id;
  GetCursorPos(&point);
  SetForegroundWindow(window);
  command = TrackPopupMenu(slot->menu, TPM_RETURNCMD | TPM_RIGHTBUTTON, point.x, point.y, 0, window, NULL);
  if (command != 0) {
    fltk2goTrayAction(tray_id, (int)command);
  }
  slot = fltk2go_slot_by_id(tray_id);
  if (slot != NULL && slot->window == window) {
    PostMessageW(window, WM_NULL, 0, 0);
  }
}

static LRESULT CALLBACK fltk2go_window_proc(HWND window, UINT message, WPARAM wparam, LPARAM lparam) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_window(window);
  if (message == FLTK2GO_TRAY_MESSAGE && slot != NULL) {
    if (lparam == WM_LBUTTONUP) {
      fltk2goTrayClick(slot->tray_id);
    }
    if (lparam == WM_RBUTTONUP || lparam == WM_CONTEXTMENU) {
      fltk2go_show_menu(slot);
    }
    return 0;
  }
  return DefWindowProcW(window, message, wparam, lparam);
}

int fltk2go_tray_create(int tray_id, const unsigned char *pixels, int width, int height) {
  fltk2go_tray_slot *slot = NULL;
  HINSTANCE instance = GetModuleHandleW(NULL);
  HICON icon;
  int index;
  if (pixels == NULL || width <= 0 || height <= 0 || fltk2go_slot_by_id(tray_id) != NULL) {
    return 0;
  }
  for (index = 0; index < FLTK2GO_TRAY_LIMIT; index++) {
    if (!fltk2go_trays[index].used) {
      slot = &fltk2go_trays[index];
      break;
    }
  }
  if (slot == NULL) {
    return 0;
  }
  if (!fltk2go_class_registered) {
    WNDCLASSW cls;
    ZeroMemory(&cls, sizeof(cls));
    cls.lpfnWndProc = fltk2go_window_proc;
    cls.hInstance = instance;
    cls.lpszClassName = fltk2go_class_name;
    if (!RegisterClassW(&cls) && GetLastError() != ERROR_CLASS_ALREADY_EXISTS) {
      return 0;
    }
    fltk2go_class_registered = 1;
  }
  icon = fltk2go_icon_from_pixels(width, height, pixels);
  if (icon == NULL) {
    return 0;
  }
  slot->window = CreateWindowExW(0, fltk2go_class_name, L"fltk2go", 0, 0, 0, 0, 0, HWND_MESSAGE, NULL, instance, NULL);
  if (slot->window == NULL) {
    DestroyIcon(icon);
    return 0;
  }
  ZeroMemory(&slot->icon, sizeof(slot->icon));
  slot->icon.cbSize = sizeof(slot->icon);
  slot->icon.hWnd = slot->window;
  slot->icon.uID = (UINT)tray_id;
  slot->icon.uFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP;
  slot->icon.uCallbackMessage = FLTK2GO_TRAY_MESSAGE;
  slot->icon.hIcon = icon;
  if (!Shell_NotifyIconW(NIM_ADD, &slot->icon)) {
    DestroyWindow(slot->window);
    DestroyIcon(icon);
    slot->window = NULL;
    slot->icon.hIcon = NULL;
    return 0;
  }
  slot->used = 1;
  slot->tray_id = tray_id;
  slot->menu = NULL;
  return 1;
}

int fltk2go_tray_set_tooltip(int tray_id, const char *tooltip) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_id(tray_id);
  NOTIFYICONDATAW next;
  if (slot == NULL) {
    return 0;
  }
  next = slot->icon;
  if (!fltk2go_utf8_to_wide(tooltip, next.szTip, (int)(sizeof(next.szTip) / sizeof(wchar_t)))) {
    return 0;
  }
  next.uFlags = NIF_TIP;
  if (!Shell_NotifyIconW(NIM_MODIFY, &next)) {
    return 0;
  }
  slot->icon = next;
  return 1;
}

int fltk2go_tray_set_icon(int tray_id, const unsigned char *pixels, int width, int height) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_id(tray_id);
  HICON icon;
  HICON previous;
  if (slot == NULL || pixels == NULL) {
    return 0;
  }
  icon = fltk2go_icon_from_pixels(width, height, pixels);
  if (icon == NULL) {
    return 0;
  }
  previous = slot->icon.hIcon;
  slot->icon.hIcon = icon;
  slot->icon.uFlags = NIF_ICON;
  if (!Shell_NotifyIconW(NIM_MODIFY, &slot->icon)) {
    slot->icon.hIcon = previous;
    DestroyIcon(icon);
    return 0;
  }
  if (previous != NULL) {
    DestroyIcon(previous);
  }
  return 1;
}

void fltk2go_tray_menu_begin(int tray_id) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_id(tray_id);
  if (slot == NULL) {
    return;
  }
  if (slot->pending != NULL) {
    DestroyMenu(slot->pending);
  }
  slot->pending = CreatePopupMenu();
}

void fltk2go_tray_menu_abort(int tray_id) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_id(tray_id);
  if (slot != NULL && slot->pending != NULL) {
    DestroyMenu(slot->pending);
    slot->pending = NULL;
  }
}

int fltk2go_tray_menu_commit(int tray_id) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_id(tray_id);
  if (slot == NULL || slot->pending == NULL) {
    return 0;
  }
  if (slot->menu != NULL) {
    DestroyMenu(slot->menu);
  }
  slot->menu = slot->pending;
  slot->pending = NULL;
  return 1;
}

int fltk2go_tray_menu_add(int tray_id, int parent_id, int item_id, const char *title, int separator, int enabled) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_id(tray_id);
  HMENU parent;
  wchar_t label[256];
  UINT flags;
  if (slot == NULL || slot->pending == NULL) {
    return 0;
  }
  parent = slot->pending;
  if (parent_id != 0) {
    MENUITEMINFOW info;
    ZeroMemory(&info, sizeof(info));
    info.cbSize = sizeof(info);
    info.fMask = MIIM_SUBMENU;
    if (!GetMenuItemInfoW(slot->pending, (UINT)parent_id, FALSE, &info) || info.hSubMenu == NULL) {
      return 0;
    }
    parent = info.hSubMenu;
  }
  if (separator) {
    return AppendMenuW(parent, MF_SEPARATOR, 0, NULL) ? 1 : 0;
  }
  if (!fltk2go_utf8_to_wide(title, label, 256)) {
    return 0;
  }
  flags = MF_STRING;
  if (!enabled) {
    flags |= MF_GRAYED;
  }
  return AppendMenuW(parent, flags, (UINT_PTR)item_id, label) ? 1 : 0;
}

int fltk2go_tray_menu_attach(int tray_id, int item_id) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_id(tray_id);
  HMENU submenu;
  MENUITEMINFOW info;
  if (slot == NULL || slot->pending == NULL) {
    return 0;
  }
  submenu = CreatePopupMenu();
  if (submenu == NULL) {
    return 0;
  }
  ZeroMemory(&info, sizeof(info));
  info.cbSize = sizeof(info);
  info.fMask = MIIM_SUBMENU;
  info.hSubMenu = submenu;
  if (!SetMenuItemInfoW(slot->pending, (UINT)item_id, FALSE, &info)) {
    DestroyMenu(submenu);
    return 0;
  }
  return 1;
}

void fltk2go_tray_close(int tray_id) {
  fltk2go_tray_slot *slot = fltk2go_slot_by_id(tray_id);
  if (slot == NULL) {
    return;
  }
  Shell_NotifyIconW(NIM_DELETE, &slot->icon);
  if (slot->icon.hIcon != NULL) {
    DestroyIcon(slot->icon.hIcon);
  }
  if (slot->menu != NULL) {
    DestroyMenu(slot->menu);
  }
  if (slot->pending != NULL) {
    DestroyMenu(slot->pending);
  }
  if (slot->window != NULL) {
    DestroyWindow(slot->window);
  }
  ZeroMemory(slot, sizeof(*slot));
}
