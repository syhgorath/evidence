//go:build webview && darwin

package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Gözlemci gerçek süreçlerde: kökün torunları (kısa ömürlü dahil), komut satırları, çıkış kodları ve bir torunun
// açtığı bağlantı. Kök, testin başlattığı kabuk (izleme modunda: izlenen uygulama).
func TestProbeRealProcesses(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(400 * time.Millisecond) // bağlantı örnekleme aralığından uzun açık kalsın
		fmt.Fprint(w, "ok")
	}))
	port := ln.Addr().(*net.TCPAddr).Port
	if got := probeListener(port); got != os.Getpid() {
		t.Fatalf("portu dinleyen süreç %d, beklenen %d", got, os.Getpid())
	}
	script := fmt.Sprintf(`sleep 0.5; bash -c "git --version >/dev/null; /usr/bin/false; curl -s http://127.0.0.1:%d/ >/dev/null"; sleep 0.3`, port)
	cmd := exec.Command("bash", "-c", script)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p := startProbe(cmd.Process.Pid, "")
	if p == nil {
		t.Fatal("gözlemci başlamadı")
	}
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()
	var log []string
	cmds := map[int]string{}
	timeout := time.After(10 * time.Second)
collect:
	for {
		select {
		case e := <-p.ch():
			switch e.kind {
			case probeProc:
				cmds[e.pid] = e.text
			case probeExit:
				log = append(log, fmt.Sprintf("çıkış %q %d", cmds[e.pid], e.code))
			case probeConn:
				log = append(log, fmt.Sprintf("bağlantı %q %s", cmds[e.pid], e.text))
			}
		case <-done:
			time.Sleep(300 * time.Millisecond)
			break collect
		case <-timeout:
			t.Fatal("zaman aşımı")
		}
	}
	p.stop()
	got := strings.Join(log, "\n")
	for _, want := range []string{
		`git --version" 0`, // git, Xcode araçlarında tam yoluyla yeniden exec eder: "…/usr/bin/git --version"
		`çıkış "/usr/bin/false" 1`,
		fmt.Sprintf(`bağlantı "curl -s http://127.0.0.1:%d/" 127.0.0.1:%d`, port, port),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("yok: %s\n%s", want, got)
		}
	}
}

// Günlük: kök sürecin sistem günlüğüne yazdığı hata gelir, olağan kayıt gelmez (maskeleme kayıtta: Recorder.Log).
func TestProbeLog(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang yok")
	}
	dir := t.TempDir()
	src := `#include <os/log.h>
#include <unistd.h>
int main(){ sleep(2); os_log_t l=os_log_create("dev.test.evidence","deneme");
 os_log(l,"olağan kayıt"); os_log_error(l,"push reddedildi: token=%{public}s","demo_tok_abcdefghij1234567890"); sleep(1); }`
	if err := os.WriteFile(dir+"/l.c", []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("clang", "-o", dir+"/l", dir+"/l.c").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	cmd := exec.Command(dir + "/l")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p := startProbe(cmd.Process.Pid, "")
	defer p.stop()
	timeout := time.After(8 * time.Second)
	for {
		select {
		case e := <-p.ch():
			if e.kind != probeLog {
				continue
			}
			if strings.Contains(e.text, "olağan") {
				t.Fatalf("olağan kayıt gelmemeli: %s", e.text)
			}
			if e.text != "l: hata: push reddedildi: token=demo_tok_abcdefghij1234567890" || e.pid != cmd.Process.Pid {
				t.Fatalf("%d %q", e.pid, e.text)
			}
			cmd.Wait()
			return
		case <-timeout:
			t.Fatal("günlük satırı gelmedi")
		}
	}
}
