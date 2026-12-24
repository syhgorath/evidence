//go:build webview && darwin

package main

// AppKit pencereleri yalnız ana iş parçacığında kurulur: test ikilisinin ana goroutine'i ana iş parçacığına
// kilitlenir, testler ayrı goroutine'de koşar ve AppKit işlerini onMainThread ile ona yollar.

import (
	"os"
	"runtime"
	"testing"

	"evidence/internal/store"
)

func init() { runtime.LockOSThread() }

// mainThread: ana iş parçacığının kuyruğu (sıralı; uygulamadaki webview Dispatch gibi beklemeden ekler).
var mainThread = make(chan func(), 256)

// mainDispatch: uygulamadaki dispatch'in test karşılığı.
func mainDispatch(f func()) { mainThread <- f }

func TestMain(m *testing.M) {
	done := make(chan int)
	go func() { done <- m.Run() }()
	for {
		select {
		case f := <-mainThread:
			f()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func onMainThread(f func()) {
	ok := make(chan struct{})
	mainThread <- func() { f(); close(ok) }
	<-ok
}

// Form açılırken (Detay, Durdur sonrası özet) uygulama pencereleri öne getirilir; gizlenmiş izleme çerçevesi
// ve paneli bununla yeniden belirmemeli (önceden her açılışta bulunulan masaüstünde donmuş halde kalıyordu).
func TestShowWindowKeepsWatchFrameHidden(t *testing.T) {
	var shown, after bool
	onMainThread(func() {
		watchShow(store.XRayRect{X: 0, Y: 0, W: 8, H: 8})
		shown = watchVisible()
		watchHide()
		orderFrontWindows()
		after = watchVisible()
		watchHide()
	})
	if !shown {
		t.Fatal("watchShow çerçeveyi göstermedi; test bir şey ölçmüyor")
	}
	if after {
		t.Fatal("gizlenmiş izleme çerçevesi/paneli, pencereler öne getirilince yeniden göründü")
	}
}
