package watch

import (
	"net"
	"net/url"
	"strconv"
)

// LoopbackPort: tarayıcıdaki adres yerel bir sunucunun mu ("http://127.0.0.1:50127/…" → 50127); değilse 0.
// İzleme modu, tarayıcıda açık yerel web arayüzlerinde (GitArc, KeyLab, Evidence) tarayıcıyı değil, o portu
// dinleyen süreci izler.
func LoopbackPort(raw string) int {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return 0
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return 0
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 || port > 65535 {
		return 0
	}
	return port
}
