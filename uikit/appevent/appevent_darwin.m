#import <Cocoa/Cocoa.h>

extern void fltk2goAppReopen(void);
extern void fltk2goAppQuit(void);

@interface Fltk2goAppEvents : NSObject
+ (void)fltk2goQuit:(id)sender;
+ (void)fltk2goReceive:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply;
@end

@implementation Fltk2goAppEvents
+ (void)fltk2goQuit:(id)sender {
  (void)sender;
  fltk2goAppQuit();
}
+ (void)fltk2goReceive:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply {
  (void)reply;
  if (event.eventID == kAEQuitApplication) {
    fltk2goAppQuit();
    return;
  }
  if (event.eventID == kAEReopenApplication) {
    fltk2goAppReopen();
  }
}
@end

static id fltk2goQuitTarget;
static SEL fltk2goQuitAction;
static int fltk2goQuitItemSaved;

static NSMenuItem *fltk2goQuitMenuItem(void) {
  NSMenu *menu = NSApp.mainMenu.itemArray.firstObject.submenu;
  for (NSMenuItem *item in menu.itemArray) {
    if (item.action == @selector(terminate:) || item.action == @selector(fltk2goQuit:)) {
      return item;
    }
  }
  return nil;
}

void fltk2go_appevent_set_reopen(int enabled) {
  [NSApplication sharedApplication];
  NSAppleEventManager *events = [NSAppleEventManager sharedAppleEventManager];
  if (enabled) {
    [events setEventHandler:[Fltk2goAppEvents class]
                andSelector:@selector(fltk2goReceive:reply:)
              forEventClass:kCoreEventClass
                 andEventID:kAEReopenApplication];
    return;
  }
  [events removeEventHandlerForEventClass:kCoreEventClass andEventID:kAEReopenApplication];
}

void fltk2go_appevent_set_quit(int enabled) {
  [NSApplication sharedApplication];
  NSAppleEventManager *events = [NSAppleEventManager sharedAppleEventManager];
  NSMenuItem *item = fltk2goQuitMenuItem();
  if (enabled) {
    [events setEventHandler:[Fltk2goAppEvents class]
                andSelector:@selector(fltk2goReceive:reply:)
              forEventClass:kCoreEventClass
                 andEventID:kAEQuitApplication];
    if (item != nil && !fltk2goQuitItemSaved) {
      fltk2goQuitTarget = item.target;
      fltk2goQuitAction = item.action;
      fltk2goQuitItemSaved = 1;
    }
    if (item != nil) {
      item.target = [Fltk2goAppEvents class];
      item.action = @selector(fltk2goQuit:);
    }
    return;
  }
  [events removeEventHandlerForEventClass:kCoreEventClass andEventID:kAEQuitApplication];
  if (item != nil && fltk2goQuitItemSaved) {
    item.target = fltk2goQuitTarget;
    item.action = fltk2goQuitAction;
  }
  fltk2goQuitTarget = nil;
  fltk2goQuitAction = NULL;
  fltk2goQuitItemSaved = 0;
}
