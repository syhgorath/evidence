package watch

import (
	"fmt"
	"strings"

	"evidence/internal/store"
)

// Erişilebilirlik öğelerinin karşılaştırması: aynı öğe (kimlik) iki örnekte bulunur ve durumu kıyaslanır.

// maxElemEvents: tek örnekte en çok bu kadar öğe olayı yazılır (sayfa değişince yüzlerce öğe değişebilir).
const maxElemEvents = 8

type elemState struct {
	name     string
	title    string
	label    string
	value    string
	disabled bool
}

// elemKey: öğenin örnekler arası kimliği. Geliştiricinin verdiği kimlik varsa o; yoksa rol, yol ve kaba konum.
// Yazı kimliğe girmez: "Merge" → "Kuyrukta…" aynı düğmenin değişmesidir, yeni bir öğe değil.
func elemKey(e store.XRayElem) string {
	if e.Identifier != "" || e.DOMID != "" {
		return e.Role + "|" + e.Identifier + "|#" + e.DOMID
	}
	pos := ""
	if f := e.Frame; f != nil {
		pos = fmt.Sprintf("@%d,%d", f.X/16, f.Y/16)
	}
	return e.Role + "|" + e.Path + "|" + pos
}

func stateOf(e store.XRayElem) elemState {
	name := e.Title
	for _, v := range []string{e.Label, e.Value} {
		if name == "" {
			name = v
		}
	}
	return elemState{name: name, title: e.Title, label: e.Label, value: e.Value, disabled: e.Disabled}
}

func shortRole(role string) string { return strings.TrimPrefix(role, "AX") }

func describe(role string, s elemState) string {
	if s.name == "" {
		return shortRole(role)
	}
	return fmt.Sprintf("%s %q", shortRole(role), s.name)
}

// diffElems: önceki ve yeni öğe kümesi arasındaki olay metinleri (en çok maxElemEvents, fazlası özetlenir).
func diffElems(prev map[string]elemState, roles map[string]string, next []store.XRayElem) ([]string, map[string]elemState) {
	cur := map[string]elemState{}
	var order []string
	for _, e := range next {
		k := elemKey(e)
		if _, dup := cur[k]; dup {
			continue
		}
		cur[k] = stateOf(e)
		roles[k] = e.Role
		order = append(order, k)
	}
	var out []string
	for _, k := range order {
		s := cur[k]
		p, had := prev[k]
		switch {
		case !had && s.name != "":
			out = append(out, "yeni öğe: "+describe(roles[k], s))
		case had:
			out = append(out, changes(roles[k], p, s)...)
		}
	}
	for k, p := range prev {
		if _, still := cur[k]; !still && p.name != "" {
			out = append(out, "kayboldu: "+describe(roles[k], p))
		}
	}
	if len(out) > maxElemEvents {
		rest := len(out) - maxElemEvents
		out = append(out[:maxElemEvents], fmt.Sprintf("… ve %d öğe değişikliği daha", rest))
	}
	return out, cur
}

func changes(role string, p, s elemState) []string {
	var out []string
	who := describe(role, p)
	if p.disabled != s.disabled {
		if s.disabled {
			out = append(out, who+" devre dışı oldu")
		} else {
			out = append(out, who+" etkin oldu")
		}
	}
	for _, f := range []struct{ label, a, b string }{
		{"yazısı", p.title, s.title}, {"etiketi", p.label, s.label}, {"değeri", p.value, s.value},
	} {
		if f.a != f.b {
			out = append(out, fmt.Sprintf("%s %s: %q → %q", who, f.label, f.a, f.b))
		}
	}
	return out
}

// DescribeElem: tıklanan öğenin kısa adı, ör. `Button "Merge"` (zaman çizgisindeki TIK satırı için).
func DescribeElem(e store.XRayElem) string { return describe(e.Role, stateOf(e)) }
