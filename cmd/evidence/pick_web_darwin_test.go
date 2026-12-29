//go:build webview && darwin

package main

// Web içerikli hedef (WKWebView; Tauri, Wails ve KeyLab gibi uygulamalar): WebKit erişilebilirlik ağacını ilk
// sorguda kurar, o sorgu boş/hata döner. Seçicinin ilk dokunuşu (tek tıklama) bu yüzden öğe yerine pencereyi
// seçiyordu (gerçek kullanımda KeyLab'da "öğe seçemiyorum", 2026-12-25).

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"evidence/internal/store"
)

// webTargetSrc: tek düğmeli sayfa; düğme sayfada sabit yerde. Pencere numarasını, sayfa yüklenince düğmenin
// ekran yerini (Quartz) yazar. Kendi ağacına dokunmaz (ilk sorguyu test yapar).
const webTargetSrc = `#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
@interface D : NSObject <WKNavigationDelegate>
@property NSWindow *w;
@end
@implementation D
- (void)webView:(WKWebView *)v didFinishNavigation:(WKNavigation *)n {
	dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 300 * NSEC_PER_MSEC), dispatch_get_main_queue(), ^{
		NSRect s = [self.w convertRectToScreen:[v convertRect:v.bounds toView:nil]];
		CGFloat h = [[NSScreen screens][0] frame].size.height;
		printf("btn %d %d %d %d\n", (int)(s.origin.x + 40), (int)(h - NSMaxY(s) + 40), 200, 60);
		fflush(stdout);
	});
}
@end
int main() { @autoreleasepool {
	[NSApplication sharedApplication];
	[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
	NSWindow *w = [[NSWindow alloc] initWithContentRect:NSMakeRect(160, 160, 420, 260)
		styleMask:NSWindowStyleMaskTitled backing:NSBackingStoreBuffered defer:NO];
	w.level = NSFloatingWindowLevel;
	w.title = @"Evidence web e2e";
	WKWebView *v = [[WKWebView alloc] initWithFrame:w.contentView.bounds];
	D *d = [D new];
	d.w = w;
	v.navigationDelegate = d;
	w.contentView = v;
	[v loadHTMLString:@"<body style='margin:0'><button style='position:absolute;left:40px;top:40px;width:200px;height:60px'>Create PR</button></body>" baseURL:nil];
	[w orderFrontRegardless];
	printf("%lu\n", (unsigned long)w.windowNumber);
	fflush(stdout);
	[NSApp run];
} }
`

type webTarget struct {
	pid int
	btn store.XRayRect
}

// startWebTarget: web hedefini derleyip başlatır; düğmenin yeri gelince döner (erişilebilirlik ağacına dokunmadan).
func startWebTarget(t *testing.T) webTarget {
	t.Helper()
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang yok")
	}
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/web.m", []byte(webTargetSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("clang", "-fobjc-arc", "-framework", "Cocoa", "-framework", "WebKit",
		"-o", dir+"/web", dir+"/web.m").CombinedOutput(); err != nil {
		t.Fatalf("web hedefi derlenmedi: %v\n%s", err, out)
	}
	cmd := exec.Command(dir + "/web")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	sc := bufio.NewScanner(stdout)
	lines := make(chan string, 4)
	go func() {
		for sc.Scan() {
			lines <- strings.TrimSpace(sc.Text())
		}
	}()
	tg := webTarget{pid: cmd.Process.Pid}
	for got := 0; got < 2; got++ {
		select {
		case l := <-lines:
			if strings.HasPrefix(l, "btn ") {
				fmt.Sscanf(l, "btn %d %d %d %d", &tg.btn.X, &tg.btn.Y, &tg.btn.W, &tg.btn.H)
			} else if _, err := strconv.ParseUint(l, 10, 32); err != nil {
				t.Fatalf("web hedefi: beklenmeyen satır %q", l)
			}
		case <-time.After(15 * time.Second):
			t.Fatal("web hedefi açılmadı")
		}
	}
	return tg
}

// İlk dokunuş: seçici web hedefine bir kez değince (tek tıklama ya da ilk fare hareketi) düğmeyi bulur.
func TestPickWebFirstTouch(t *testing.T) {
	requireAX(t)
	tg := startWebTarget(t)
	x, y := center(tg.btn)
	var hover store.XRayRect
	var ok bool
	onMainThread(func() {
		pickMove(tg.pid, x, y)
		hover, ok = pickHover()
		pickClose()
	})
	if !ok || !near(hover, tg.btn) {
		t.Fatalf("ilk dokunuşta vurgu %v (ok=%v), beklenen düğme %v", hover, ok, tg.btn)
	}
}

// Vurgu, Evidence öne gelemese de çalışır: izleme seçiminin katmanı uygulama etkin değilken de fare hareketini
// alır (gerçek kullanımda etkin uygulama KeyLab kaldı, katman fare hareketi almadı, vurgu hiç çıkmadı).
func TestWatchSelectionTracksMouseInactive(t *testing.T) {
	done := make(chan error, 1)
	go func() { _, err := selectWatchTarget(mainDispatch); done <- err }()
	var tracks bool
	var poll time.Duration
	waitFor(t, "seçim katmanı açıldı", func() bool {
		var open bool
		onMainThread(func() { open, tracks = selTracksMouse(); poll = selKeyPoll() })
		return open
	})
	onMainThread(func() { cancelSelection(); restoreWindows() })
	if err := <-done; err != errSelectionCancelled {
		t.Fatalf("seçim: %v", err)
	}
	if poll < time.Millisecond || poll > 10*time.Millisecond {
		t.Errorf("⌘'ye %v aralıkla bakılıyor; hızlı ⌘+tıklama uygulamaya kaçar", poll)
	}
	if !tracks {
		t.Fatal("izleme seçiminin katmanı uygulama etkin değilken fare hareketi almıyor (vurgu çıkmaz)")
	}
}

// Gerçek seçim katmanında üzerine gelmek yeter: öğe vurgulanır, onu saran kart bilinir, yol yazılır; ↑ yolda kartı
// işaretler. EVIDENCE_SHOT verilirse katmanın görüntüsü oraya kaydedilir (gözle bakmak için).
func TestWatchSelectionHoverLayers(t *testing.T) {
	requireAX(t)
	tg := startE2ETarget(t)
	g := tg.where(t)
	done := make(chan error, 1)
	go func() { _, err := selectWatchTarget(mainDispatch); done <- err }()
	x, y := center(g["create"])
	waitFor(t, "seçim katmanı açıldı", func() (open bool) { onMainThread(func() { open, _ = selTracksMouse() }); return open })
	// ⌘ basılı değilken tıklamalar uygulamaya gider, basılıyken gitmez; bırakınca yine gider
	var pass [3]bool
	onMainThread(func() {
		pass[0] = selPassesClicks()
		selHold(true)
		pass[1] = selPassesClicks()
		selHold(false)
		pass[2] = selPassesClicks()
		selHold(true)
	})
	if pass != [3]bool{true, false, true} {
		t.Fatalf("tıklamalar uygulamaya geçiyor mu (bırakık, basılı, bırakık): %v", pass)
	}
	waitForDiag(t, "katmanda vurgu", func() (ok bool) {
		onMainThread(func() { ok = selHoverAt(x, y) })
		return ok
	}, func() string {
		return fmt.Sprintf("(noktada en öndeki pencere %d, hedef %d)", watchTopAt(x, y), tg.wid)
	})
	var rects []store.XRayRect
	var trail, up string
	onMainThread(func() { rects, trail = pickRects, pickTrail })
	if p := os.Getenv("EVIDENCE_SHOT"); p != "" {
		time.Sleep(300 * time.Millisecond)
		exec.Command("/usr/sbin/screencapture", "-x", "-R",
			fmt.Sprintf("%d,%d,%d,%d", tg.rect.X-60, tg.rect.Y-60, tg.rect.W+260, tg.rect.H+120), p).Run()
	}
	onMainThread(func() { pickLevel(true); up = pickTrail; cancelSelection(); restoreWindows() })
	if err := <-done; err != errSelectionCancelled {
		t.Fatalf("seçim: %v", err)
	}
	if len(rects) < 3 || !near(rects[0], g["create"]) || !contains(rects[1], g["merge"]) {
		t.Fatalf("katmanlar %v; düğme, kart ve pencere bekleniyordu", rects)
	}
	if !strings.HasSuffix(trail, `› [Düğme "Create PR"]`) || !strings.HasPrefix(trail, "Pencere") {
		t.Fatalf("yol %q", trail)
	}
	if !strings.HasSuffix(up, `] › Düğme "Create PR"`) {
		t.Fatalf("↑ sonrası yol %q", up)
	}
}

// macOS 27 izni uygulama başına verir: izinsiz uygulamada (KeyLab) seçici nedenini yazar, izleyici öğe okumaya
// güvenmez; izinli uygulamada (Chrome) başka uygulamaların reddi takibi kapatmaz.
func TestPerAppPermission(t *testing.T) {
	old := axReadable
	defer func() { axReadable = old }()
	const chrome, keylab = 1 << 28, 1<<28 + 1 // var olmayan süreçler
	axReadable = func(pid int) bool { return pid == chrome }
	if !newWatcher(watchTarget{pid: chrome}, mainDispatch).trusted || newWatcher(watchTarget{pid: keylab}, mainDispatch).trusted {
		t.Fatal("izleyici izni hedef uygulamaya göre belirlemedi")
	}
	var refused, moved string
	var hover, fin bool
	onMainThread(func() {
		pickMove(keylab, 10, 10)
		refused = pickTrail
		_, hover = pickHover()
		pickMove(chrome, 10, 10)
		moved = pickTrail
		_, fin = pickFinish()
		pickClose()
	})
	if refused != refusedText || hover {
		t.Fatalf("izinsiz uygulamada yazı %q, vurgu %v", refused, hover)
	}
	if moved != "" || fin {
		t.Fatalf("izinli uygulamaya geçince eski yazı kaldı: %q (seçim %v)", moved, fin)
	}
}
