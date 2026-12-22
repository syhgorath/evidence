package mcp

// MCP araç tanımları (ad, açıklama, girdi şeması). Davranış server.go'daki call'da.

var (
	filesProp  = map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Değişen dosyalar (repo köküne göre yol)"}
	commitProp = map[string]any{"type": "string", "description": "Commit SHA (7-40 hane), varsa"}
	idProp     = map[string]any{"type": "integer", "minimum": 1, "description": "Bulgu numarası"}
	noteProp   = map[string]any{"type": "string", "description": "Not"}
)

func schema(props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

func tools() []toolDefinition {
	return []toolDefinition{
		{
			Name:        "evidence_list",
			Description: "Bu projenin bulgularını kısa liste olarak döndürür (no, durum, başlık, görsel sayısı). Varsayılan: aktif olanlar (open + in_progress).",
			InputSchema: schema(map[string]any{
				"status": map[string]any{"type": "string", "enum": []string{"active", "all", "archived", "open", "in_progress", "fixed", "verified", "wontfix"}, "description": "Süzgeç; varsayılan active. all arşivi içermez"},
				"query":  map[string]any{"type": "string", "description": "Arama: her sözcük başlık, metin, bağlam ya da notlarda geçmeli; #12 numarayla eşleşir"},
			}),
		},
		{
			Name:        "evidence_get",
			Description: "Bir bulgunun tüm ayrıntısı: açıklama, beklenen davranış, adımlar, bağlam, geçmiş ve ekran görüntüleri (görsel olarak).",
			InputSchema: schema(map[string]any{
				"id":     idProp,
				"images": map[string]any{"type": "boolean", "description": "Ekran görüntülerini ekle (varsayılan true)"},
			}, "id"),
		},
		{
			Name:        "evidence_start",
			Description: "Bulguyu 'in_progress' (üzerinde çalışılıyor) yapar. Düzeltmeye başlarken çağır.",
			InputSchema: schema(map[string]any{"id": idProp, "note": noteProp}, "id"),
		},
		{
			Name:        "evidence_fixed",
			Description: "Bulguyu 'fixed' (AI düzeltti, kullanıcı doğrulaması bekliyor) yapar. Not zorunlu: ne değişti, neden, nasıl doğrulandı. Değişen dosyaları files'a, commit attıysan SHA'sını commit'e yaz.",
			InputSchema: schema(map[string]any{"id": idProp, "note": noteProp, "files": filesProp, "commit": commitProp}, "id", "note"),
		},
		{
			Name:        "evidence_comment",
			Description: "Bulguya durum değiştirmeden not ekler (soru, engel, ara bulgu).",
			InputSchema: schema(map[string]any{"id": idProp, "note": noteProp, "files": filesProp, "commit": commitProp}, "id", "note"),
		},
		{
			Name:        "evidence_add",
			Description: "Çalışırken fark ettiğin ama şimdi düzeltmeyeceğin yeni bir bulgu kaydeder (kaynak: ai).",
			InputSchema: schema(map[string]any{
				"title":       map[string]any{"type": "string"},
				"description": map[string]any{"type": "string"},
				"expected":    map[string]any{"type": "string", "description": "Beklenen davranış"},
				"steps":       map[string]any{"type": "string", "description": "Tekrarlama adımları"},
				"context":     map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Dosya, satır, ekran gibi bağlam"},
				"priority":    map[string]any{"type": "string", "enum": []string{"high", "normal", "low"}},
				"tags":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Küçük harf etiketler (ör. ui, api)"},
			}, "title"),
		},
	}
}
