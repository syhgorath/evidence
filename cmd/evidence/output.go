package main

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"evidence/internal/export"
	"evidence/internal/store"
)

func statusLabel(s string) string { return export.StatusLabel(s) }

// listLine: "#12   açık         ! Başlık  [2 görsel] #ui #css" (! yüksek, ↓ düşük öncelik).
func listLine(f *store.Finding) string {
	mark := " "
	switch f.Priority {
	case store.PriorityHigh:
		mark = "!"
	case store.PriorityLow:
		mark = "↓"
	}
	line := fmt.Sprintf("#%-4d %-12s %s %s", f.ID, statusLabel(f.Status), mark, f.Title)
	if len(f.Images) > 0 {
		line += fmt.Sprintf("  [%d görsel]", len(f.Images))
	}
	for _, t := range f.Tags {
		line += " #" + t
	}
	return line
}

func printFinding(w io.Writer, st *store.Store, f *store.Finding) {
	fmt.Fprintf(w, "#%d  %s  [%s, kaynak: %s, öncelik: %s]\n", f.ID, f.Title, statusLabel(f.Status), f.Source, export.PriorityLabel(f.Priority))
	if len(f.Tags) > 0 {
		fmt.Fprintf(w, "Etiketler: %s\n", strings.Join(f.Tags, ", "))
	}
	if f.Archived {
		fmt.Fprintln(w, "Arşivde")
	}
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
