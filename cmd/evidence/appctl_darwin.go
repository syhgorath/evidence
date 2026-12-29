//go:build webview && darwin

package main

// Uygulama denetimi: hızlı kayıttan sonra gizlenme (odak önceki uygulamaya döner), pencere görünürlüğü,
// ön plandaki uygulamanın adı (bağlam için) ve oturum açılışında başlatma (SMAppService, macOS 13+).

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework ServiceManagement
#import <Cocoa/Cocoa.h>
#import <ServiceManagement/ServiceManagement.h>
#include <stdlib.h>
#include <string.h>

// evidenceHideApp: pencereleri kapatmadan gizler, Dock'tan kaldırır; macOS odağı önceki uygulamaya verir.
static void evidenceHideApp(void) {
	[NSApp hide:nil];
	[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
}

// evidencePickFolder: yerel klasör seçme penceresi (ana iş parçacığında, kipli). Seçilen yol strdup'lanır
// (free edilmeli); vazgeçilirse NULL.
static char *evidencePickFolder(void) {
	NSOpenPanel *p = [NSOpenPanel openPanel];
	p.canChooseDirectories = YES;
	p.canChooseFiles = NO;
	p.allowsMultipleSelection = NO;
	p.canCreateDirectories = NO;
	p.prompt = @"Seç";
	p.message = @"Projenin kod klasörünü seçin";
	p.directoryURL = [NSURL fileURLWithPath:[NSHomeDirectory() stringByAppendingPathComponent:@"Developer"]];
	[NSApp activateIgnoringOtherApps:YES];
	if ([p runModal] != NSModalResponseOK || p.URL == nil) return NULL;
	return strdup(p.URL.path.fileSystemRepresentation);
}

// evidenceWindowOnScreen: ana pencere açık mı (başka uygulamanın arkasında olsa da).
static int evidenceWindowOnScreen(void) {
	if ([NSApp isHidden]) return 0;
	for (NSWindow *w in [NSApp windows]) {
		if ([w canBecomeMainWindow] && [w isVisible] && ![w isMiniaturized]) return 1;
	}
	return 0;
}

// evidenceWindowVisible: uygulama etkin ve ana penceresi görünür mü.
static int evidenceWindowVisible(void) { return [NSApp isActive] && evidenceWindowOnScreen(); }

// evidenceTestWindow: açık bir ana pencere (test); close ile kapanır.
static void evidenceTestWindow(int close) {
	static NSWindow *w = nil;
	if (close) { [w close]; w = nil; return; }
	w = [[NSWindow alloc] initWithContentRect:NSMakeRect(40, 40, 120, 80) styleMask:NSWindowStyleMaskTitled
		backing:NSBackingStoreBuffered defer:NO]; // close bırakır (releasedWhenClosed)
	[w orderFrontRegardless];
}

// evidenceFrontmostApp: ön plandaki uygulamanın adı (Evidence'ın kendisiyse NULL). Dönen bellek free edilmeli.
static char *evidenceFrontmostApp(void) {
	NSRunningApplication *app = [[NSWorkspace sharedWorkspace] frontmostApplication];
	if (app == nil || [app.bundleIdentifier isEqualToString:[[NSBundle mainBundle] bundleIdentifier]]) return NULL;
	NSString *name = app.localizedName ?: app.bundleIdentifier;
	if (name == nil) return NULL;
	return strdup([name UTF8String]);
}

// evidenceLoginItemStatus: 0 kayıtlı değil, 1 açık, 2 kullanıcı onayı bekliyor, 3 bulunamadı, -1 desteklenmiyor.
static int evidenceLoginItemStatus(void) {
	if (@available(macOS 13.0, *)) {
		return (int)[[SMAppService mainAppService] status];
	}
	return -1;
}

// evidenceSetLoginItem: hata yoksa NULL, varsa açıklama (free edilmeli).
static char *evidenceSetLoginItem(int on) {
	if (@available(macOS 13.0, *)) {
		NSError *err = nil;
		BOOL ok = on ? [[SMAppService mainAppService] registerAndReturnError:&err]
		             : [[SMAppService mainAppService] unregisterAndReturnError:&err];
		if (ok) return NULL;
		return strdup([[err localizedDescription] UTF8String]);
	}
	return strdup("macOS 13 ya da üstü gerekli");
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// hideApp: ana iş parçacığında.
func hideApp() { C.evidenceHideApp() }

// windowVisible: ana iş parçacığında.
func windowVisible() bool { return C.evidenceWindowVisible() == 1 }

// windowOnScreen: Evidence etkin olmasa da penceresi açık mı; ana iş parçacığında.
func windowOnScreen() bool { return C.evidenceWindowOnScreen() == 1 }

// testWindow: test için ana pencere açar / kapatır; ana iş parçacığında.
func testWindow(open bool) { C.evidenceTestWindow(boolC(!open)) }

// frontmostApp: ana iş parçacığında; Evidence öndeyse boş.
func frontmostApp() string {
	cs := C.evidenceFrontmostApp()
	if cs == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(cs))
	return C.GoString(cs)
}

// loginItemStatus: "enabled" | "disabled" | "requires_approval" | "unsupported".
func loginItemStatus() string {
	switch C.evidenceLoginItemStatus() {
	case 1:
		return "enabled"
	case 2:
		return "requires_approval"
	case 0, 3:
		return "disabled"
	}
	return "unsupported"
}

// setLoginItem: oturum açılışında başlatmayı açar/kapatır. Ana iş parçacığında.
func setLoginItem(on bool) error {
	v := C.int(0)
	if on {
		v = 1
	}
	if cs := C.evidenceSetLoginItem(v); cs != nil {
		defer C.free(unsafe.Pointer(cs))
		return errors.New(C.GoString(cs))
	}
	return nil
}

// pickFolder: ana iş parçacığında çağrılır (onMain); vazgeçilirse false.
func pickFolder() pickedFolder {
	cs := C.evidencePickFolder()
	if cs == nil {
		return pickedFolder{}
	}
	defer C.free(unsafe.Pointer(cs))
	return pickedFolder{C.GoString(cs), true}
}
