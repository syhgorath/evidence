package main

// axAPIDisabled: kAXErrorAPIDisabled; hedef uygulama sorguyu izin yok diye reddetti.
const axAPIDisabled = -25211

// axStatus: Erişilebilirlik izninin durumu. "granted": okunabiliyor; "denied": izin yok; "blocked": sistem izin var
// diyor ama denenen bütün uygulamalar sorguyu reddetti (2026-12-26: Ayarlar "Verildi" yazarken hiçbir öğe
// okunmuyordu). probe: denenen uygulamaların hata kodları; başka hatalar (yanıt vermeyen uygulama) izinle ilgili değildir.
func axStatus(trusted bool, probe []int) string {
	if !trusted {
		return "denied"
	}
	for _, e := range probe {
		if e != axAPIDisabled {
			return "granted"
		}
	}
	if len(probe) > 0 {
		return "blocked"
	}
	return "granted"
}
