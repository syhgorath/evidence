package store

import (
	"fmt"
	"strings"
)

// Summary: x-ray'in AI ve Markdown için düz metin özeti.
func (x *XRay) Summary() string {
	if x == nil {
		return ""
	}
	var b strings.Builder
	if x.App != nil && x.App.Name != "" {
		fmt.Fprintf(&b, "Uygulama: %s", x.App.Name)
		if x.App.Version != "" {
			fmt.Fprintf(&b, " %s", x.App.Version)
		}
		if x.App.Bundle != "" {
			fmt.Fprintf(&b, " (%s)", x.App.Bundle)
		}
		b.WriteString("\n")
	}
	line := func(label, v string) {
		if v != "" {
			fmt.Fprintf(&b, "%s: %s\n", label, v)
		}
	}
	line("Pencere", x.Window)
	line("Adres", x.URL)
	line("Belge", x.Document)
	if r := x.Region; r != nil {
		fmt.Fprintf(&b, "Bölge: %d,%d %d×%d\n", r.X, r.Y, r.W, r.H)
	}
	if len(x.Elements) > 0 {
		b.WriteString("Bölgedeki öğeler:\n")
		for _, e := range x.Elements {
			b.WriteString("- " + e.Describe() + "\n")
		}
	}
	if len(x.Text) > 0 {
		b.WriteString("Görüntüdeki yazılar (OCR):\n")
		for _, t := range x.Text {
			b.WriteString("  " + t + "\n")
		}
	}
	for _, ex := range x.Extra {
		fmt.Fprintf(&b, "%s:\n", ex.Title)
		for _, l := range ex.Lines {
			b.WriteString("  " + l + "\n")
		}
	}
	if len(x.Timeline) > 0 {
		b.WriteString("Zaman çizgisi (izleme; kaydın başından saniye):\n")
		for _, e := range x.Timeline {
			b.WriteString("  " + e.Line() + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// Describe: öğenin tek satırlık tanımı: AXButton "Kaydet" #save .btn.primary @ 812,440 240×32 [AXWindow › AXGroup].
func (e XRayElem) Describe() string {
	parts := []string{e.Role}
	if e.Subrole != "" {
		parts[0] += "/" + e.Subrole
	}
	for _, v := range []string{e.Title, e.Label} {
		if v != "" {
			parts = append(parts, fmt.Sprintf("%q", v))
		}
	}
	if e.Value != "" {
		parts = append(parts, fmt.Sprintf("değer=%q", e.Value))
	}
	if e.Disabled {
		parts = append(parts, "[devre dışı]")
	}
	if e.Identifier != "" {
		parts = append(parts, "id="+e.Identifier)
	}
	if e.DOMID != "" {
		parts = append(parts, "#"+e.DOMID)
	}
	if len(e.DOMClasses) > 0 {
		parts = append(parts, "."+strings.Join(e.DOMClasses, "."))
	}
	if f := e.Frame; f != nil {
		parts = append(parts, fmt.Sprintf("@ %d,%d %d×%d", f.X, f.Y, f.W, f.H))
	}
	if e.Path != "" {
		parts = append(parts, "["+e.Path+"]")
	}
	return strings.Join(parts, " ")
}
