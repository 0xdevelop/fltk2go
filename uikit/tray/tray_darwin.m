#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>

extern void fltk2goTrayClick(int trayID);
extern void fltk2goTrayAction(int trayID, int itemID);

@interface Fltk2goTrayTarget : NSObject
@property(nonatomic, assign) int trayID;
@property(nonatomic, assign) NSStatusItem *statusItem;
@property(nonatomic, retain) NSMenu *menu;
- (void)fltk2goClick:(id)sender;
- (void)fltk2goMenu:(id)sender;
@end

@implementation Fltk2goTrayTarget
- (void)fltk2goClick:(id)sender {
  (void)sender;
  NSEvent *event = [NSApp currentEvent];
  BOOL menuGesture = event != nil && (event.type == NSEventTypeRightMouseUp ||
                                      (event.modifierFlags & NSEventModifierFlagControl));
  if (menuGesture && self.menu != nil && self.statusItem.button != nil) {
    [self.menu popUpMenuPositioningItem:nil
                             atLocation:NSMakePoint(0, self.statusItem.button.bounds.size.height)
                                 inView:self.statusItem.button];
    return;
  }
  fltk2goTrayClick(self.trayID);
}
- (void)fltk2goMenu:(id)sender {
  fltk2goTrayAction(self.trayID, (int)[sender tag]);
}
- (void)dealloc {
  self.menu = nil;
  [super dealloc];
}
@end

static NSMutableDictionary *fltk2goTrays;

static NSMutableDictionary *fltk2goTrayRecord(int trayID) {
  return fltk2goTrays[@(trayID)];
}

int fltk2go_tray_create(int tray_id, const unsigned char *icon, int icon_len) {
  @autoreleasepool {
    [NSApplication sharedApplication];
    if (icon == NULL || icon_len <= 0) {
      return 0;
    }
    NSData *data = [NSData dataWithBytes:icon length:(NSUInteger)icon_len];
    NSImage *image = [[NSImage alloc] initWithData:data];
    if (image == nil) {
      return 0;
    }
    NSStatusItem *item = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
    if (item == nil || item.button == nil) {
      [image release];
      if (item != nil) {
        [[NSStatusBar systemStatusBar] removeStatusItem:item];
      }
      return 0;
    }
    image.size = NSMakeSize(18, 18);
    item.button.image = image;
    [image release];

    Fltk2goTrayTarget *target = [[Fltk2goTrayTarget alloc] init];
    target.trayID = tray_id;
    target.statusItem = item;
    item.button.target = target;
    item.button.action = @selector(fltk2goClick:);
    [item.button sendActionOn:NSEventMaskLeftMouseUp | NSEventMaskRightMouseUp];

    if (fltk2goTrays == nil) {
      fltk2goTrays = [[NSMutableDictionary alloc] init];
    }
    fltk2goTrays[@(tray_id)] = [NSMutableDictionary dictionaryWithObjectsAndKeys:
      item, @"item",
      target, @"target",
      nil];
    [target release];
    return 1;
  }
}

int fltk2go_tray_set_tooltip(int tray_id, const char *tooltip) {
  @autoreleasepool {
    NSStatusItem *item = fltk2goTrayRecord(tray_id)[@"item"];
    if (item == nil || item.button == nil) {
      return 0;
    }
    item.button.toolTip = tooltip == NULL ? @"" : [NSString stringWithUTF8String:tooltip];
    return 1;
  }
}

int fltk2go_tray_set_icon(int tray_id, const unsigned char *icon, int icon_len) {
  @autoreleasepool {
    NSStatusItem *item = fltk2goTrayRecord(tray_id)[@"item"];
    if (item == nil || item.button == nil || icon == NULL || icon_len <= 0) {
      return 0;
    }
    NSData *data = [NSData dataWithBytes:icon length:(NSUInteger)icon_len];
    NSImage *image = [[NSImage alloc] initWithData:data];
    if (image == nil) {
      return 0;
    }
    image.size = NSMakeSize(18, 18);
    item.button.image = image;
    [image release];
    return 1;
  }
}

void fltk2go_tray_menu_begin(int tray_id) {
  @autoreleasepool {
    NSMutableDictionary *record = fltk2goTrayRecord(tray_id);
    if (record == nil) {
      return;
    }
    NSMenu *menu = [[[NSMenu alloc] init] autorelease];
    menu.autoenablesItems = NO;
    record[@"pendingMenu"] = menu;
    record[@"pendingMenus"] = [NSMutableDictionary dictionaryWithObject:menu forKey:@0];
    record[@"pendingItems"] = [NSMutableDictionary dictionary];
  }
}

void fltk2go_tray_menu_abort(int tray_id) {
  @autoreleasepool {
    NSMutableDictionary *record = fltk2goTrayRecord(tray_id);
    [record removeObjectForKey:@"pendingMenu"];
    [record removeObjectForKey:@"pendingMenus"];
    [record removeObjectForKey:@"pendingItems"];
  }
}

int fltk2go_tray_menu_commit(int tray_id) {
  @autoreleasepool {
    NSMutableDictionary *record = fltk2goTrayRecord(tray_id);
    Fltk2goTrayTarget *target = record[@"target"];
    NSMenu *menu = record[@"pendingMenu"];
    if (record == nil || target == nil || menu == nil) {
      return 0;
    }
    target.menu = menu.numberOfItems == 0 ? nil : menu;
    [record removeObjectForKey:@"pendingMenu"];
    [record removeObjectForKey:@"pendingMenus"];
    [record removeObjectForKey:@"pendingItems"];
    return 1;
  }
}

int fltk2go_tray_menu_add(int tray_id, int parent_id, int item_id, const char *title, int separator, int enabled) {
  @autoreleasepool {
    NSMutableDictionary *record = fltk2goTrayRecord(tray_id);
    Fltk2goTrayTarget *target = record[@"target"];
    NSMenu *menu = record[@"pendingMenu"];
    if (record == nil || target == nil || menu == nil) {
      return 0;
    }
    NSMutableDictionary *menus = record[@"pendingMenus"];
    NSMenu *parent = menus[@(parent_id)];
    if (parent == nil) {
      return 0;
    }
    if (separator) {
      [parent addItem:[NSMenuItem separatorItem]];
      return 1;
    }
    NSString *label = title == NULL ? @"" : [NSString stringWithUTF8String:title];
    NSMenuItem *menuItem = [[[NSMenuItem alloc] initWithTitle:label action:@selector(fltk2goMenu:) keyEquivalent:@""] autorelease];
    menuItem.tag = item_id;
    menuItem.target = target;
    menuItem.enabled = enabled ? YES : NO;
    [parent addItem:menuItem];
    record[@"pendingItems"][@(item_id)] = menuItem;
    return 1;
  }
}

int fltk2go_tray_menu_attach(int tray_id, int item_id) {
  NSMutableDictionary *record = fltk2goTrayRecord(tray_id);
  NSMenuItem *menuItem = record[@"pendingItems"][@(item_id)];
  if (menuItem == nil) {
    return 0;
  }
  if (menuItem.submenu == nil) {
    NSMenu *submenu = [[[NSMenu alloc] init] autorelease];
    submenu.autoenablesItems = NO;
    menuItem.submenu = submenu;
    record[@"pendingMenus"][@(item_id)] = submenu;
  }
  return 1;
}

void fltk2go_tray_close(int tray_id) {
  @autoreleasepool {
    NSMutableDictionary *record = fltk2goTrayRecord(tray_id);
    NSStatusItem *item = record[@"item"];
    Fltk2goTrayTarget *target = record[@"target"];
    target.menu = nil;
    target.statusItem = nil;
    if (item != nil) {
      item.menu = nil;
      [[NSStatusBar systemStatusBar] removeStatusItem:item];
    }
    [fltk2goTrays removeObjectForKey:@(tray_id)];
  }
}
