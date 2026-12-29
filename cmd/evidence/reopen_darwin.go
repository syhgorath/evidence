//go:build webview && darwin

package main

// Uygulama açıkken yeniden açılınca (Dock simgesi, Finder, `open`) macOS "reopen" olayı yollar. Pencere kapatılınca
// gizlendiğinden (statusbar_darwin.go) AppKit'in varsayılanı onu geri getirmez; olayı burada karşılarız.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

extern void evidenceShowWindow(void);
extern void evidenceHideWindow(void);

@interface EvidenceReopen : NSObject
@end
@implementation EvidenceReopen
- (void)reopen:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply { evidenceShowWindow(); }
@end

static void evidenceHandleReopen(void) {
	static EvidenceReopen *target = nil;
	if (target == nil) target = [[EvidenceReopen alloc] init]; // olay yöneticisi hedefi tutmaz
	[[NSAppleEventManager sharedAppleEventManager] setEventHandler:target andSelector:@selector(reopen:reply:)
		forEventClass:kCoreEventClass andEventID:kAEReopenApplication];
}

// evidenceSendReopen: Dock tıklaması gibi (test).
static void evidenceSendReopen(void) {
	NSAppleEventDescriptor *e = [NSAppleEventDescriptor appleEventWithEventClass:kCoreEventClass eventID:kAEReopenApplication
		targetDescriptor:[NSAppleEventDescriptor currentProcessDescriptor] returnID:kAutoGenerateReturnID transactionID:kAnyTransactionID];
	AppleEvent reply = {typeNull, NULL};
	[[NSAppleEventManager sharedAppleEventManager] dispatchRawAppleEvent:[e aeDesc] withRawReply:&reply handlerRefCon:(SRefCon)1];
	AEDisposeDesc(&reply);
}
*/
import "C"

// handleReopen: ana iş parçacığında, uygulama açılışını bitirdikten sonra.
func handleReopen() { C.evidenceHandleReopen() }

// closeToMenuBar: kırmızı düğme gibi pencereyi gizler; sendReopen: Dock tıklaması gibi (test, ana iş parçacığında).
func closeToMenuBar() { C.evidenceHideWindow() }
func sendReopen()     { C.evidenceSendReopen() }
