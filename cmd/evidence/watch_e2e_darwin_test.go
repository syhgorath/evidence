//go:build webview && darwin

package main

// İzleme akışının uçtan uca testi: seçimden sonrası (runWatch) gerçek bir hedef pencerede, gerçek çerçeve,
// panel, yakalama ve gözlemciyle koşar; tıklamalar ve düğmeler (Durdur, Detay, Kaydet) uygulamadaki giriş
// noktalarından verilir. Hedef, clang ile derlenen ayrı bir uygulama: içi düzenli renk değiştiren küçük bir
// pencere. Form açılırken uygulama pencereleri öne getirilir (front → showWindow); test de out'ta bunu yapar.
// Kapsam dışı: kısayol, seçim ekranı, masaüstleri arası geçiş, gerçek fare. Ekran kaydı izni yoksa atlanır.

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"evidence/internal/capture"
	"evidence/internal/store"
)

// e2eTargetSrc: hedef uygulama: içi renk değiştiren pencere, içinde bir kart (NSBox) ve iki düğme. stdin
// komutları: "cover" (önüne opak yeşil pencere), "ghost" (önüne neredeyse saydam pencere), "uncover" (önündekini
// kaldır), "shift" (kartı 10 nokta sağa kaydır), "rebuild" (kartı ve düğmelerini kaldırıp aynı başlıkla başka yerde
// yeniden kur: eski erişilebilirlik öğeleri geçersizleşir, web arayüzünün yeniden çizilmesi gibi), "where" (kart ve
// düğmelerin ekran yeri, Quartz: "ad x y w h"), "status <yazı>" (kartın durum yazısı), "title <yazı>" (kartın başlığı), "still" (öne gelmeyi bırak), "half" (yalnız sağını örten pencere kalır). Kartta PR adresi yazılıdır.
const e2eTargetSrc = `#import <Cocoa/Cocoa.h>
static NSWindow *cover = nil;
static BOOL still = NO; // pencere artık kendini öne almaz
static NSBox *card = nil;
static NSButton *createB = nil, *mergeB = nil;
static NSTextField *statusL = nil;
static void where(NSString *name, NSView *v) {
	NSRect r = [v.window convertRectToScreen:[v convertRect:v.bounds toView:nil]];
	CGFloat H = [[NSScreen screens][0] frame].size.height;
	printf("%s %.0f %.0f %.0f %.0f\n", name.UTF8String, r.origin.x, H - r.origin.y - r.size.height, r.size.width, r.size.height);
}
static void buildCard(NSWindow *w, NSPoint at) {
	[card removeFromSuperview];
	card = [[NSBox alloc] initWithFrame:NSMakeRect(at.x, at.y, 210, 110)];
	card.title = @"PR #387";
	createB = [[NSButton alloc] initWithFrame:NSMakeRect(8, 10, 90, 28)];
	createB.title = @"Create PR";
	createB.bezelStyle = NSBezelStyleRounded;
	mergeB = [[NSButton alloc] initWithFrame:NSMakeRect(104, 10, 90, 28)];
	mergeB.title = @"Merge";
	mergeB.bezelStyle = NSBezelStyleRounded;
	[card.contentView addSubview:createB];
	[card.contentView addSubview:mergeB];
	NSString *st = statusL ? statusL.stringValue : @"açık";
	statusL = [NSTextField labelWithString:st];
	statusL.frame = NSMakeRect(8, 44, 190, 16);
	[card.contentView addSubview:statusL];
	NSTextField *url = [NSTextField labelWithString:@"https://github.com/acme/app/pull/387"];
	url.frame = NSMakeRect(8, 62, 190, 14);
	url.font = [NSFont systemFontOfSize:9];
	[card.contentView addSubview:url];
	[w.contentView addSubview:card];
}
static void command(NSString *c, NSWindow *w) {
	if ([c isEqualToString:@"rebuild"]) { buildCard(w, NSMakePoint(40, 10)); return; }
	if ([c hasPrefix:@"status "]) { statusL.stringValue = [c substringFromIndex:7]; return; }
	if ([c hasPrefix:@"title "]) { card.title = [c substringFromIndex:6]; return; }
	if ([c isEqualToString:@"uncover"]) { [cover orderOut:nil]; return; }
	if ([c isEqualToString:@"shift"]) { [card setFrameOrigin:NSMakePoint(card.frame.origin.x + 10, card.frame.origin.y)]; return; }
	if ([c isEqualToString:@"where"]) { where(@"card", card); where(@"create", createB); where(@"merge", mergeB); fflush(stdout); return; }
	if ([c isEqualToString:@"still"]) { still = YES; return; }
	BOOL half = [c isEqualToString:@"half"];
	if (half) { still = YES; [w orderOut:nil]; }
	BOOL ghost = [c isEqualToString:@"ghost"];
	if (!ghost && !half && ![c isEqualToString:@"cover"]) return;
	if (cover == nil) cover = [[NSWindow alloc] initWithContentRect:w.frame styleMask:NSWindowStyleMaskBorderless
		backing:NSBackingStoreBuffered defer:NO];
	NSRect f = w.frame;
	if (half) { f.origin.x += 80; f.size.width -= 80; }
	[cover setFrame:f display:YES];
	cover.backgroundColor = [NSColor colorWithSRGBRed:0 green:1 blue:0 alpha:1];
	cover.alphaValue = ghost ? 0.05 : 1;
	[cover orderFrontRegardless];
}
int main(void) { @autoreleasepool {
	[NSApplication sharedApplication];
	[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
	NSWindow *w = [[NSWindow alloc] initWithContentRect:NSMakeRect(40, 80, 260, 160)
		styleMask:NSWindowStyleMaskTitled backing:NSBackingStoreBuffered defer:NO];
	w.title = @"evidence-e2e";
	buildCard(w, NSMakePoint(20, 20));
	[w orderFrontRegardless];
	printf("%ld\n", (long)w.windowNumber);
	fflush(stdout);
	__block int n = 0;
	[NSTimer scheduledTimerWithTimeInterval:0.25 repeats:YES block:^(NSTimer *t) {
		n++;
		w.backgroundColor = (n % 2) ? [NSColor systemRedColor] : [NSColor systemBlueColor];
		// test, kullanıcının o sırada kullandığı uygulamaların (öne gelen pencerelerinin) arkasında kalmasın
		if (!still) [w orderFrontRegardless];
		if (cover.isVisible) [cover orderFrontRegardless];
	}];
	dispatch_async(dispatch_get_global_queue(0, 0), ^{
		char line[64];
		while (fgets(line, sizeof line, stdin)) {
			NSString *c = [[NSString stringWithUTF8String:line] stringByTrimmingCharactersInSet:
				[NSCharacterSet whitespaceAndNewlineCharacterSet]];
			dispatch_async(dispatch_get_main_queue(), ^{ command(c, w); });
		}
	});
	[NSApp run];
} }
`

// e2eWait: form ve kapanış için üst sınır (normalde bir iki örnek aralığı sürer).
const e2eWait = 30 * time.Second

type e2eTarget struct {
	pid  int
	wid  uint32
	rect store.XRayRect
	in   io.Writer   // hedefin stdin'i (komutlar)
	out  chan string // hedefin stdout satırları
}

// where: kart ve düğmelerin ekran yeri (Quartz).
func (tg e2eTarget) where(t *testing.T) map[string]store.XRayRect {
	t.Helper()
	tg.say(t, "where")
	out := map[string]store.XRayRect{}
	for len(out) < 3 {
		select {
		case l := <-tg.out:
			var name string
			var r store.XRayRect
			if _, err := fmt.Sscanf(l, "%s %d %d %d %d", &name, &r.X, &r.Y, &r.W, &r.H); err != nil {
				t.Fatalf("where: %q: %v", l, err)
			}
			out[name] = r
		case <-time.After(5 * time.Second):
			t.Fatal("hedef yerleri yazmadı")
		}
	}
	return out
}

// say: hedefe komut ("cover", "ghost", "uncover").
func (tg e2eTarget) say(t *testing.T, cmd string) {
	t.Helper()
	if _, err := io.WriteString(tg.in, cmd+"\n"); err != nil {
		t.Fatal(err)
	}
}

// startE2ETarget: hedef uygulamayı derleyip başlatır; penceresi ekranda ve yakalanabilir olunca döner.
func startE2ETarget(t *testing.T) e2eTarget {
	t.Helper()
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang yok")
	}
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/target.m", []byte(e2eTargetSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("clang", "-fobjc-arc", "-framework", "Cocoa", "-o", dir+"/target", dir+"/target.m").CombinedOutput(); err != nil {
		t.Fatalf("hedef derlenmedi: %v\n%s", err, out)
	}
	cmd := exec.Command(dir + "/target")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	lines := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			lines <- strings.TrimSpace(sc.Text())
		}
	}()
	var wid uint64
	select {
	case l := <-lines:
		if wid, err = strconv.ParseUint(l, 10, 32); err != nil {
			t.Fatalf("pencere numarası okunamadı: %q", l)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("hedef pencere açılmadı")
	}
	tg := e2eTarget{pid: cmd.Process.Pid, wid: uint32(wid), in: stdin, out: lines}
	// pencere açıldıktan hemen sonra sistem onu birkaç nokta kaydırabilir: yer oturana (art arda 3 okuma aynı) beklenir
	same := 0
	waitFor(t, "hedef pencere ekranda ve yeri oturmuş", func() bool {
		r, ok := windowRect(tg.wid)
		if ok && r.W > 0 && r == tg.rect {
			same++
		} else {
			same = 0
		}
		tg.rect = r
		return same >= 3
	})
	// pencere numarası ilk çizimden önce gelir; yüklü makinede ilk yakalama "could not create image" verebilir
	var png []byte
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		if png, err = capture.Window(tg.wid); err == nil {
			break
		}
		if time.Now().After(end) {
			t.Skipf("ekran kaydı izni yok (%v); uçtan uca izleme testi atlandı", err)
		}
	}
	ocrLines(png) // Vision ilk çağrıda modelini yükler (soğukta saniyeler): Detay'ın süresine karışmasın
	return tg
}

type e2eOut struct {
	x     *store.XRay
	shots int
	live  bool
}

type e2eWatch struct {
	outs     chan e2eOut
	gaveBack chan struct{}
	done     chan struct{}
}

// startE2EWatch: hedef pencereyi izlemeye başlar; çerçeve ya da panel ekrana gelince döner.
func startE2EWatch(t *testing.T, tg e2eTarget) *e2eWatch {
	t.Helper()
	return startE2EWatchOn(t, watchTarget{rect: tg.rect, pid: tg.pid, wid: tg.wid})
}

// startE2EWatchOn: verilen hedefi (öğeler dahil) izlemeye başlar.
func startE2EWatchOn(t *testing.T, target watchTarget) *e2eWatch {
	t.Helper()
	if watchListening() || frameVisible() {
		t.Fatal("önceki izleme kapanmamış (sinyaller ya da çerçeve duruyor)")
	}
	w := &e2eWatch{outs: make(chan e2eOut, 4), gaveBack: make(chan struct{}), done: make(chan struct{})}
	out := func(shots [][]byte, x *store.XRay, live bool) {
		mainDispatch(orderFrontWindows) // formu açan front() gibi
		w.outs <- e2eOut{x: x, shots: len(shots), live: live}
	}
	go func() {
		defer close(w.done)
		runWatch(target, mainDispatch, out, func() { close(w.gaveBack) })
	}()
	t.Cleanup(func() {
		watchStopPressed()
		select {
		case <-w.done:
		case <-time.After(e2eWait):
			t.Error("izleme kapanmadı")
		}
	})
	// hazır: döngü sinyalleri dinliyor ve çerçeve ekranda (yalnız görünürlük yetmez: önceki izlemeden kalmış olabilir)
	waitFor(t, "izleme hazır", func() bool { return watchListening() && frameVisible() })
	return w
}

func (w *e2eWatch) next(t *testing.T, what string) e2eOut {
	t.Helper()
	select {
	case o := <-w.outs:
		return o
	case <-time.After(e2eWait):
		t.Fatalf("form açılmadı: %s\n%s", what, watcherStacks())
		return e2eOut{}
	}
}

func (w *e2eWatch) ended(t *testing.T) {
	t.Helper()
	select {
	case <-w.done:
	case <-time.After(e2eWait):
		t.Fatal("izleme bitmedi")
	}
}

// frameVisible: çerçeve ya da panel ekranda mı (ana iş parçacığının kuyruğunda, önceki işlerden sonra).
func frameVisible() bool {
	var v bool
	onMainThread(func() { v = watchVisible() })
	return v
}

func watchListening() bool {
	watchCbMu.Lock()
	defer watchCbMu.Unlock()
	return watchSig != nil
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	waitForDiag(t, what, ok, func() string { return "" })
}

// waitForDiag: waitFor; olmazsa diag'ın o anki açıklamasıyla düşer.
func waitForDiag(t *testing.T, what string, ok func() bool, diag func() string) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("beklenen olmadı: %s %s", what, diag())
}

func clickIn(r store.XRayRect) { watchClicked(float64(r.X+r.W/2), float64(r.Y+r.H/2)) }

func countKind(x *store.XRay, kind string) int {
	n := 0
	for _, e := range x.Timeline {
		if e.Kind == kind {
			n++
		}
	}
	return n
}

// Tıklanmadan Durdur: kayıt yok, form açılmaz, uygulama eski haline döner, çerçeve kalmaz.
func TestWatchE2EStopBeforeClick(t *testing.T) {
	tg := startE2ETarget(t)
	w := startE2EWatch(t, tg)
	watchClicked(float64(tg.rect.X-40), float64(tg.rect.Y-40)) // çerçeve dışı: kayıt başlamaz
	time.Sleep(2 * watchTick)
	watchStopPressed()
	w.ended(t)
	select {
	case <-w.gaveBack:
	default:
		t.Error("kayıt yokken uygulama eski haline dönmedi")
	}
	if len(w.outs) > 0 {
		t.Error("kayıt yokken form açıldı")
	}
	if frameVisible() {
		t.Error("Durdur'dan sonra çerçeve/panel ekranda kaldı")
	}
}

// Detay → form (izleme sürer, çerçeve kalır) → Durdur → son hal formda, çerçeve ve panel kalmaz. Gerçek
// denemede bulunan hata: form açılırken pencereler öne getirilince gizlenen çerçeve geri geliyordu.
func TestWatchE2EDetailThenStop(t *testing.T) {
	tg := startE2ETarget(t)
	w := startE2EWatch(t, tg)
	clickIn(tg.rect)
	time.Sleep(4 * watchTick)
	watchDetailPressed()
	d := w.next(t, "Detay")
	if !d.live || d.shots == 0 || countKind(d.x, store.TLClick) != 1 {
		t.Fatalf("Detay: live=%v kare=%d tıklama=%d; beklenen live, kare>0, 1 tıklama", d.live, d.shots, countKind(d.x, store.TLClick))
	}
	if !frameVisible() {
		t.Error("Detay'dan sonra izleme sürmeli, çerçeve/panel kaybolmamalı")
	}
	clickIn(tg.rect)
	time.Sleep(3 * watchTick)
	watchStopPressed()
	f := w.next(t, "Durdur")
	if f.live || countKind(f.x, store.TLClick) != 2 || f.x.Source != "macos-izleme" {
		t.Fatalf("Durdur: live=%v tıklama=%d kaynak=%q; beklenen son hal, 2 tıklama", f.live, countKind(f.x, store.TLClick), f.x.Source)
	}
	w.ended(t)
	if frameVisible() {
		t.Error("Durdur'dan sonra form açılınca çerçeve/panel yeniden göründü")
	}
}

// Detay formunda Kaydet: izleme sessizce biter (ikinci form yok), çerçeve kalmaz.
func TestWatchE2EDetailThenSave(t *testing.T) {
	tg := startE2ETarget(t)
	w := startE2EWatch(t, tg)
	clickIn(tg.rect)
	time.Sleep(3 * watchTick)
	watchDetailPressed()
	w.next(t, "Detay")
	watchFinishQuiet()
	w.ended(t)
	if len(w.outs) > 0 {
		t.Error("Kaydet'ten sonra ikinci form açıldı")
	}
	if frameVisible() {
		t.Error("Kaydet'ten sonra çerçeve/panel ekranda kaldı")
	}
}

// watcherStacks: izleme döngüsünün ve yardımcılarının goroutine yığınları (takılan testin nerede beklediği).
func watcherStacks() string {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	var keep []string
	for _, g := range strings.Split(string(buf), "\n\n") {
		if strings.Contains(g, "main.(*watcher)") || strings.Contains(g, "main.runWatch") {
			keep = append(keep, g)
		}
	}
	return "izleme goroutine'leri:\n" + strings.Join(keep, "\n\n")
}
