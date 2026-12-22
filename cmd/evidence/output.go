package main

import (
	"fmt"
	"io"
	"sort"

	"evidence/internal/store"
)

var statusLabels = map[string]string{
	store.StatusOpen:       "açık",
	store.StatusInProgress: "çalışılıyor",
	store.StatusFixed:      "düzeltildi",
	store.StatusVerified:   "doğrulandı",
	store.StatusWontFix:    "yapılmayacak",
}

func statusLabel(s string) string {
	if l, ok := statusLabels[s]; ok {
		return l
	}
	return s
}

func printFinding(w io.Writer, st *store.Store, f *store.Finding) {
	fmt.Fprintf(w, "#%d  %s  [%s, kaynak: %s]\n", f.ID, f.Title, statusLabel(f.Status), f.Source)
	for _, sec := range [][2]string{{"Açıklama", f.Description}, {"Beklenen", f.Expected}, {"Adımlar", f.Steps}} {
		if sec[1] != "" {
			fmt.Fprintf(w, "\n%s:\n%s\n", sec[0], sec[1])
		}
	}
	if len(f.Context) > 0 {
		fmt.Fprintln(w, "\nBağlam:")
		keys := make([]string, 0, len(f.Context))
		for k := range f.Context {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(w, "  %s = %s\n", k, f.Context[k])
		}
	}
	if len(f.Images) > 0 {
		fmt.Fprintln(w, "\nGörseller:")
		for _, n := range f.Images {
			p, _ := st.ImagePath(f, n)
			fmt.Fprintf(w, "  %s\n", p)
		}
	}
	fmt.Fprintln(w, "\nGeçmiş:")
	for _, e := range f.History {
		line := e.At.Local().Format("2006-01-02 15:04") + "  " + e.By
		if e.Status != "" {
			line += "  → " + statusLabel(e.Status)
		}
		if e.Note != "" {
			line += "  " + e.Note
		}
		fmt.Fprintln(w, "  "+line)
	}
}
