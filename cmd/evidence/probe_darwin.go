//go:build webview && darwin

package main

// İzleme modunun süreç gözlemcisinin yerel parçaları: izlenen uygulamanın süreç ağacı (kqueue EVFILT_PROC: alt
// süreç, exec, çıkış kodu), komut satırları (KERN_PROCARGS2) ve TCP bağlantıları (proc_pidfdinfo). Yalnız
// kullanıcının kendi süreçlerinde çalışır; root, ek izin ya da imza yetkisi gerekmez. Döngü probe_flow.go'da.

/*
#include <libproc.h>
#include <sys/event.h>
#include <sys/sysctl.h>
#include <sys/proc_info.h>
#include <sys/wait.h>
#include <arpa/inet.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static int evProbeOpen(void) { return kqueue(); }
static void evProbeClose(int kq) { close(kq); }

static int evProbeWatch(int kq, int pid) {
	struct kevent ev;
	EV_SET(&ev, pid, EVFILT_PROC, EV_ADD | EV_CLEAR, NOTE_FORK | NOTE_EXEC | NOTE_EXIT | NOTE_EXITSTATUS, 0, NULL);
	return kevent(kq, &ev, 1, NULL, 0, NULL);
}

// evProbeNext: en çok ms bekler; olay yoksa 0. bits: 1 alt süreç açtı, 2 exec, 4 çıktı (code: çıkış kodu, sinyal -1).
static int evProbeNext(int kq, int ms, int *pid, int *bits, int *code) {
	struct kevent e;
	struct timespec ts = {ms / 1000, (long)(ms % 1000) * 1000000L};
	if (kevent(kq, NULL, 0, &e, 1, &ts) <= 0) return 0;
	*pid = (int)e.ident; *bits = 0; *code = 0;
	if (e.fflags & NOTE_FORK) *bits |= 1;
	if (e.fflags & NOTE_EXEC) *bits |= 2;
	if (e.fflags & NOTE_EXIT) {
		int st = (int)e.data;
		*bits |= 4;
		*code = WIFEXITED(st) ? WEXITSTATUS(st) : -1;
	}
	return 1;
}

static int evProbeChildren(int pid, int *out, int max) {
	int n = proc_listchildpids(pid, out, max * (int)sizeof(int));
	return n < 0 ? 0 : (n > max ? max : n);
}

static int evProbePPid(int pid) {
	struct proc_bsdshortinfo i;
	if (proc_pidinfo(pid, PROC_PIDT_SHORTBSDINFO, 0, &i, sizeof i) != (int)sizeof i) return -1;
	return (int)i.pbsi_ppid;
}

// evProbeArgs: komut satırı (argümanlar boşlukla); okunamazsa (süreç bitti, başkasının) boş.
static void evProbeArgs(int pid, char *out, int n) {
	int mib[3] = {CTL_KERN, KERN_PROCARGS2, pid};
	size_t sz = 0;
	out[0] = 0;
	if (sysctl(mib, 3, NULL, &sz, NULL, 0) != 0 || sz < 8) return;
	char *buf = malloc(sz);
	if (buf == NULL) return;
	if (sysctl(mib, 3, buf, &sz, NULL, 0) == 0) {
		int argc;
		memcpy(&argc, buf, sizeof argc);
		char *q = buf + sizeof argc, *end = buf + sz;
		q += strnlen(q, end - q); // çalıştırılan dosyanın yolu
		while (q < end && *q == 0) q++;
		for (int i = 0; i < argc && q < end; i++) {
			size_t used = strlen(out);
			if (used + 2 >= (size_t)n) break;
			if (i > 0) strcat(out, " ");
			strncat(out, q, n - strlen(out) - 1);
			q += strnlen(q, end - q) + 1;
		}
	}
	free(buf);
}

static int evProbeAddr(struct in_sockinfo *in, int foreign, char *out, int n) {
	char a[INET6_ADDRSTRLEN] = "";
	int port = ntohs(foreign ? in->insi_fport : in->insi_lport);
	if (in->insi_vflag & INI_IPV6) {
		inet_ntop(AF_INET6, foreign ? (void *)&in->insi_faddr.ina_6 : (void *)&in->insi_laddr.ina_6, a, sizeof a);
		return snprintf(out, n, "[%s]:%d", a, port);
	}
	inet_ntop(AF_INET, foreign ? (void *)&in->insi_faddr.ina_46.i46a_addr4 : (void *)&in->insi_laddr.ina_46.i46a_addr4, a, sizeof a);
	return snprintf(out, n, "%s:%d", a, port);
}

// evProbeTCP: sürecin TCP soketleri; listen'e dinlenen portlar, out'a dışarı açılan bağlantılar ("ip:port\n").
// Gelen bağlantılar (yerel portu sürecin dinlediği bir port: arayüzün yardımcıya istekleri) yazılmaz.
static void evProbeTCP(int pid, int *listen, int *nlisten, int maxlisten, char *out, int n) {
	int sz = proc_pidinfo(pid, PROC_PIDLISTFDS, 0, NULL, 0);
	*nlisten = 0;
	if (out) out[0] = 0;
	if (sz <= 0) return;
	struct proc_fdinfo *fds = malloc(sz);
	if (fds == NULL) return;
	sz = proc_pidinfo(pid, PROC_PIDLISTFDS, 0, fds, sz);
	int cnt = sz / (int)sizeof *fds;
	for (int pass = 0; pass < 2; pass++) {
		for (int i = 0; i < cnt; i++) {
			if (fds[i].proc_fdtype != PROX_FDTYPE_SOCKET) continue;
			struct socket_fdinfo si;
			if (proc_pidfdinfo(pid, fds[i].proc_fd, PROC_PIDFDSOCKETINFO, &si, sizeof si) < (int)sizeof si) continue;
			if (si.psi.soi_kind != SOCKINFO_TCP) continue;
			struct in_sockinfo *in = &si.psi.soi_proto.pri_tcp.tcpsi_ini;
			int lport = ntohs(in->insi_lport), state = si.psi.soi_proto.pri_tcp.tcpsi_state;
			if (pass == 0 && state == TSI_S_LISTEN && *nlisten < maxlisten) listen[(*nlisten)++] = lport;
			if (pass == 0 || out == NULL || state == TSI_S_LISTEN || in->insi_fport == 0) continue;
			int inbound = 0;
			for (int j = 0; j < *nlisten; j++) inbound |= listen[j] == lport;
			size_t used = strlen(out);
			if (inbound || used + 64 >= (size_t)n) continue;
			evProbeAddr(in, 1, out + used, n - (int)used);
			strcat(out, "\n");
		}
		if (out == NULL) break; // yalnız dinlenen portlar istendi
	}
	free(fds);
}

// evProbeListener: yerel adreste port'u dinleyen (kullanıcının) sürecin pid'i; yoksa 0.
static int evProbeListener(int port) {
	int n = proc_listallpids(NULL, 0);
	if (n <= 0) return 0;
	int *pids = calloc(n + 64, sizeof(int));
	if (pids == NULL) return 0;
	n = proc_listallpids(pids, (n + 64) * (int)sizeof(int));
	int found = 0, listen[32], nl;
	for (int i = 0; i < n && !found; i++) {
		evProbeTCP(pids[i], listen, &nl, 32, NULL, 0);
		for (int j = 0; j < nl; j++) if (listen[j] == port) found = pids[i];
	}
	free(pids);
	return found;
}
*/
import "C"

import (
	"strings"
	"unsafe"
)

func probeOpen() int              { return int(C.evProbeOpen()) }
func probeClose(kq int)           { C.evProbeClose(C.int(kq)) }
func probeWatch(kq, pid int) bool { return C.evProbeWatch(C.int(kq), C.int(pid)) == 0 }
func probePPid(pid int) int       { return int(C.evProbePPid(C.int(pid))) }
func probeListener(port int) int  { return int(C.evProbeListener(C.int(port))) }

// probeNext: kqueue'dan bir olay (en çok ms bekler); ok false: olay yok.
func probeNext(kq, ms int) (pid, bits, code int, ok bool) {
	var p, b, c C.int
	if C.evProbeNext(C.int(kq), C.int(ms), &p, &b, &c) == 0 {
		return 0, 0, 0, false
	}
	return int(p), int(b), int(c), true
}

func probeChildren(pid int) []int {
	var buf [256]C.int
	n := int(C.evProbeChildren(C.int(pid), &buf[0], C.int(len(buf))))
	out := make([]int, n)
	for i := range out {
		out[i] = int(buf[i])
	}
	return out
}

func probeArgs(pid int) string {
	var buf [2048]C.char
	C.evProbeArgs(C.int(pid), &buf[0], C.int(len(buf)))
	return C.GoString(&buf[0])
}

// probeConns: sürecin dışarı açtığı TCP bağlantıları ("140.82.121.4:443").
func probeConns(pid int) []string {
	var listen [32]C.int
	var nl C.int
	buf := (*C.char)(C.malloc(4096))
	defer C.free(unsafe.Pointer(buf))
	C.evProbeTCP(C.int(pid), &listen[0], &nl, C.int(len(listen)), buf, 4096)
	return strings.Fields(C.GoString(buf))
}
