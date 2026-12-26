package watch

import (
	"strings"

	"evidence/internal/store"
)

// maxTrail: katman yolunda en çok bu kadar öğe yazılır; vurgulanan hep içindedir.
const maxTrail = 5

// maxTrailName: yoldaki bir öğe adının en çok harfi.
const maxTrailName = 24

var roleNames = map[string]string{
	"Button": "Düğme", "StaticText": "Yazı", "Group": "Grup", "Window": "Pencere", "WebArea": "Sayfa",
	"Image": "Görsel", "Link": "Bağlantı", "TextField": "Metin alanı", "TextArea": "Metin alanı",
	"CheckBox": "Onay kutusu", "RadioButton": "Seçenek", "ScrollArea": "Kaydırma alanı", "Heading": "Başlık",
	"List": "Liste", "Row": "Satır", "Table": "Tablo", "Cell": "Hücre", "PopUpButton": "Açılır menü",
}

// Trail: seçim ekranındaki katman yolu, dıştan içe; vurgulanan köşeli ayraçta: `Pencere › Grup › [Düğme "Gönder"]`.
// nodes içten dışa sıralıdır (Picker.Layers).
func Trail(nodes []NodeInfo, level int) string {
	if level < 0 || level >= len(nodes) {
		return ""
	}
	lo := 0
	if level >= maxTrail {
		lo = level - maxTrail + 1
	}
	hi := min(lo+maxTrail, len(nodes))
	var parts []string
	if hi < len(nodes) {
		parts = append(parts, "…")
	}
	for i := hi - 1; i >= lo; i-- {
		name := trailName(nodes[i])
		if i == level {
			name = "[" + name + "]"
		}
		parts = append(parts, name)
	}
	if lo > 0 {
		parts = append(parts, "…")
	}
	return strings.Join(parts, " › ")
}

func trailName(n NodeInfo) string {
	role := shortRole(n.Role)
	if tr, ok := roleNames[role]; ok {
		role = tr
	}
	text := []rune(strings.Join(strings.Fields(n.Text), " "))
	if len(text) == 0 {
		return role
	}
	if len(text) > maxTrailName {
		text = append(text[:maxTrailName:maxTrailName], '…')
	}
	return role + ` "` + string(text) + `"`
}

// Opaque: büyük bir çizim (canvas ya da resim sayılan SVG); içindekiler erişilebilirlikte görünmez.
func Opaque(role string, r store.XRayRect) bool {
	return (role == "AXImage" || role == "AXCanvas") && r.W >= 240 && r.H >= 160
}
