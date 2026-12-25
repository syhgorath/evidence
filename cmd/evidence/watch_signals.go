//go:build webview && darwin

package main

// İzleme döngüsünün sinyalleri: yerel olaylar (Durdur, Detay, tıklama) ve arayüz (Detay formunda Kaydet) döngüye
// kanallarla ulaşır. Döngü yokken ya da meşgulken sinyal yok sayılır; ana iş parçacığı beklemez.

import "sync"

// watchSignals: izleme döngüsünün dinlediği olaylar.
type watchSignals struct {
	stop   chan struct{}   // Durdur: izleme biter, son hali formda açılır
	detail chan struct{}   // Detay: o ana kadarki hal formda, izleme sürer
	start  chan struct{}   // Başla: çerçeveye tıklamadan kaydı başlatır
	finish chan struct{}   // Detay formunda Tamam: bulgu kaydedildi, izleme sessizce biter
	clicks chan [2]float64 // küresel tıklamalar
}

var (
	watchCbMu sync.Mutex
	watchSig  *watchSignals
)

func setWatchSignals(s *watchSignals) {
	watchCbMu.Lock()
	watchSig = s
	watchCbMu.Unlock()
}

// sendSignal: döngü yoksa ya da meşgulse yok sayılır (ana iş parçacığı beklemesin).
func sendSignal(pick func(*watchSignals) chan struct{}) {
	watchCbMu.Lock()
	defer watchCbMu.Unlock()
	if watchSig != nil {
		select {
		case pick(watchSig) <- struct{}{}:
		default:
		}
	}
}

func watchStopPressed()   { sendSignal(func(s *watchSignals) chan struct{} { return s.stop }) }
func watchDetailPressed() { sendSignal(func(s *watchSignals) chan struct{} { return s.detail }) }
func watchFinishQuiet()   { sendSignal(func(s *watchSignals) chan struct{} { return s.finish }) }
func watchStartPressed()  { sendSignal(func(s *watchSignals) chan struct{} { return s.start }) }

func watchClicked(x, y float64) {
	watchCbMu.Lock()
	defer watchCbMu.Unlock()
	if watchSig != nil {
		select {
		case watchSig.clicks <- [2]float64{x, y}:
		default: // döngü yetişemiyorsa tıklama atlanır (ana iş parçacığı beklemesin)
		}
	}
}
