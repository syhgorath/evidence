// Package export: bulguları Markdown'a çevirir (issue'ya, PR'a ya da mesaja yapıştırmak için).
// Görseller metne gömülmez; dosya yolları listelenir (issue'ya sürükleyip bırakmak için).
package export

import (
	"fmt"
	"sort"
	"strings"

	"evidence/internal/store"
)

var statusLabels = map[string]string{
	store.StatusOpen:       "açık",
	store.StatusInProgress: "çalışılıyor",
	store.StatusFixed:      "düzeltildi",
	store.StatusVerified:   "doğrulandı",
	store.StatusWontFix:    "yapılmayacak",
}

// StatusLabel: durumun Türkçe karşılığı.
func StatusLabel(s string) string {
	if l, ok := statusLabels[s]; ok {
		return l
	}
	return s
}

// PriorityLabel: önceliğin Türkçe karşılığı.
func PriorityLabel(p string) string {
	switch p {
	case store.PriorityHigh:
		return "yüksek"
	case store.PriorityLow:
		return "düşük"
	}
	return "normal"
}

// ImagePath: görselin yerel yolunu verir (boşsa yalnız ad yazılır).
type ImagePath func(f *store.Finding, name string) string

// maxHistory: Markdown'a yazılan son geçmiş satırı sayısı.
const maxHistory = 8

// Finding: tek bulgunun Markdown'ı.
func Finding(f *store.Finding, img ImagePath) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## #%d %s\n\n", f.ID, oneLine(f.Title))
	b.WriteString(metaLine(f) + "\n")
	section(&b, "Açıklama", f.Description)
	section(&b, "Beklenen", f.Expected)
	section(&b, "Tekrarlama adımları", f.Steps)
	contextTable(&b, f.Context)
	images(&b, f, img)
	if f.XRay != nil {
		fmt.Fprintf(&b, "\n### X-ray\n\n```text\n%s\n```\n", f.XRay.Summary())
	}
	history(&b, f.History)
	return b.String()
}

// List: birden çok bulgunun Markdown'ı, başlıkla.
func List(project, title string, list []*store.Finding, img ImagePath) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: %s (%d)\n", project, title, len(list))
	for _, f := range list {
		b.WriteString("\n")
		b.WriteString(Finding(f, img))
	}
	return b.String()
}

func metaLine(f *store.Finding) string {
	parts := []string{"**Durum:** " + StatusLabel(f.Status)}
	if f.Priority != "" {
		parts = append(parts, "**Öncelik:** "+PriorityLabel(f.Priority))
	}
	if len(f.Tags) > 0 {
		parts = append(parts, "**Etiketler:** `"+strings.Join(f.Tags, "`, `")+"`")
	}
	src := "sen"
	if f.Source == store.ByAI {
		src = "AI"
	}
	parts = append(parts, "**Proje:** "+f.Project, "**Kaydeden:** "+src, f.CreatedAt.Local().Format("2006-01-02"))
	return strings.Join(parts, " · ")
}

func section(b *strings.Builder, title, body string) {
	if strings.TrimSpace(body) == "" {
		return
	}
	fmt.Fprintf(b, "\n### %s\n\n%s\n", title, body)
}

func contextTable(b *strings.Builder, ctx map[string]string) {
	if len(ctx) == 0 {
		return
	}
	keys := make([]string, 0, len(ctx))
	for k := range ctx {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b.WriteString("\n### Bağlam\n\n| Anahtar | Değer |\n|---|---|\n")
	for _, k := range keys {
		fmt.Fprintf(b, "| %s | %s |\n", cell(k), cell(ctx[k]))
	}
}

func images(b *strings.Builder, f *store.Finding, img ImagePath) {
	if len(f.Images) == 0 {
		return
	}
	b.WriteString("\n### Ekran görüntüleri\n\n")
	for _, n := range f.Images {
		if p := img(f, n); p != "" {
			fmt.Fprintf(b, "- `%s` — `%s`\n", n, p)
		} else {
			fmt.Fprintf(b, "- `%s`\n", n)
		}
	}
}

func history(b *strings.Builder, events []store.Event) {
	if len(events) == 0 {
		return
	}
	start := 0
	if len(events) > maxHistory {
		start = len(events) - maxHistory
	}
	b.WriteString("\n### Geçmiş\n\n")
	if start > 0 {
		fmt.Fprintf(b, "- … (%d eski satır)\n", start)
	}
	for _, e := range events[start:] {
		who := "sen"
		if e.By == store.ByAI {
			who = "AI"
		}
		line := e.At.Local().Format("2006-01-02 15:04") + " · " + who
		if e.Status != "" {
			line += " · " + StatusLabel(e.Status)
		}
		if e.Note != "" {
			line += " — " + oneLine(e.Note)
		}
		if e.Commit != "" {
			line += " (commit `" + e.Commit + "`)"
		}
		if len(e.Files) > 0 {
			line += " · dosyalar: `" + strings.Join(e.Files, "`, `") + "`"
		}
		b.WriteString("- " + line + "\n")
	}
}

// oneLine: başlık ve liste satırı için satır sonlarını boşluğa çevirir.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// cell: tablo hücresi: satır sonu ve | kaçışlanır.
func cell(s string) string { return strings.ReplaceAll(oneLine(s), "|", `\|`) }
