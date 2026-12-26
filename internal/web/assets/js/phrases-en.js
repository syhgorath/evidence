// İngilizce ifade tablosu (i18ndata.js). exact: tam metin; patterns: sayı/ad içeren metinler (sırayla uygulanır).
// Yalnız arayüzün kendi metinleri; kullanıcı verisi (başlık, açıklama, not, bağlam, x-ray) translate="no" ile hiç
// çevrilmez. Eksik ifade Türkçe kalır; yeni metin eklerken buraya da ekleyin.
// Menü çubuğu, bölge seçici ve komut satırı Türkçedir (yerel kod).

const exact = {
  // genel
  'Evidence': 'Evidence', 'Projeler': 'Projects', '🗑 Çöp': '🗑 Trash', 'Çöp': 'Trash', 'Ayarlar': 'Settings',
  'Tamam': 'OK', 'Vazgeç': 'Cancel', 'Kaydet': 'Save', 'Kapat': 'Close', 'Ekle': 'Add', 'Sil': 'Delete',
  'Kaldır': 'Remove', 'Düzenle': 'Edit', '✎ Düzenle': '✎ Edit', 'Kopyala': 'Copy', 'Devam et': 'Continue',
  'Geri al': 'Undo', 'Uygula': 'Apply', 'Sen': 'You', 'AI': 'AI', 'Commit': 'Commit', 'Normal': 'Normal',
  'Yüksek': 'High', 'Düşük': 'Low', '▲ Yüksek': '▲ High', '▼ Düşük': '▼ Low', 'Öncelik': 'Priority',
  'Başlık': 'Title', 'Açıklama': 'Description', 'Beklenen': 'Expected', 'Tekrarlama adımları': 'Steps to reproduce',
  'Bağlam': 'Context', 'Etiketler': 'Tags', 'Etiketler ': 'Tags ', 'Proje': 'Project', 'Proje:': 'Project:',
  'Geçmiş': 'History', 'Disk': 'Disk', 'Ad': 'Name', 'X-ray': 'X-ray', 'şimdi': 'just now', 'kapalı': 'off',
  // durumlar
  'Açık': 'Open', 'Çalışılıyor': 'In progress', 'Düzeltildi': 'Fixed', 'Doğrulandı': 'Verified', 'Yapılmayacak': "Won't fix",
  'Kapalı': 'Off',
  // kenar çubuğu, araç çubuğu, süzgeçler
  'Ekran kaydı izni yok': 'No screen recording permission',
  "Ekrandan seçme ve hızlı kayıt kısayolu için gerekli. Ayarlar'da": 'Needed for screen selection and the quick capture shortcut. In Settings, turn on',
  "'ı açın, sonra yeniden başlatın.": ', then relaunch.',
  'Ayarları aç': 'Open Settings', 'Yeniden başlat': 'Relaunch', 'Yeni bulgu (⌘N)': 'New finding (⌘N)',
  '+ Yeni bulgu': '+ New finding', 'Yeni bulgu': 'New finding', 'Ayarlar › AI bağlantıları': 'Settings › AI connections',
  'Proje ayarları': 'Project settings', 'Çöpü boşalt': 'Empty trash',
  'Ara: başlık, metin, etiket, not, #no  (⌘F)': 'Search: title, text, tag, note, #no  (⌘F)',
  'Kaydeden': 'Recorded by', 'Hepsi': 'All', 'Yalnız ekran görüntüsü olanlar': 'Only findings with screenshots',
  '🖼 Görselli': '🖼 With images', 'Kapananları arşivle': 'Archive closed',
  'Görünen bulguları Markdown olarak kopyala': 'Copy visible findings as Markdown', 'Aktif': 'Active',
  'Onay bekliyor': 'Awaiting verification', 'Tümü': 'All', 'Arşiv': 'Archive', 'Soldan bir bulgu seçin ya da': 'Select a finding on the left or press',
  'ile yeni bulgu ekleyin.': 'to add a new one.', 'Henüz proje yok. İlk bulguyu eklerken proje adını yazın.': 'No projects yet. Type a project name when adding the first finding.',
  'Hızlı kayıt:': 'Quick capture:', 'Kısayol çalışmıyor:': 'Shortcut not working:',
  // liste ve çöp
  'Süzgeçlere uyan bulgu yok.': 'No findings match the filters.', 'Aktif bulgu yok.': 'No active findings.',
  'Onay bekleyen bulgu yok.': 'Nothing awaiting verification.', 'Bu projede bulgu yok.': 'No findings in this project.',
  'Arşiv boş.': 'Archive is empty.', 'Sonuç yok.': 'No results.', 'Çöp boş.': 'Trash is empty.', 'Kalıcı sil': 'Delete permanently',
  'Kalıcı silindi': 'Deleted permanently', 'Bulgular ve görselleri diskten silinir. Bu geri alınamaz.': 'The findings and their images are deleted from disk. This cannot be undone.',
  'Çöpteki bulgular geri alınabilir ya da kalıcı silinebilir.': 'Findings in the trash can be restored or deleted permanently.',
  // ayrıntı
  'Düzenleme kaydedilmedi': 'Edit not saved', 'Değişiklikler kaybolacak.': 'Your changes will be lost.',
  'Bu işlem için not yazın (ne eksik kaldı?)': 'Write a note for this (what is still missing?)', 'Not eklendi': 'Note added',
  'Çöpe taşı': 'Move to trash', '✓ Doğrula ve kapat': '✓ Verify and close', 'Düzelmemiş, yeniden aç': 'Not fixed, reopen',
  'Kendim düzelttim, kapat': 'I fixed it, close', 'Yeniden aç': 'Reopen', 'Arşivden çıkar': 'Unarchive', 'Arşivle': 'Archive',
  'Markdown olarak panoya kopyala (issue için)': 'Copy as Markdown (for an issue)', '⧉ Markdown': '⧉ Markdown',
  'Not (yeniden açarken ne eksik kaldığını yazın; AI bunu okur)': 'Note (when reopening, say what is still missing; the AI reads it)',
  'Not ekle': 'Add note', '(virgülle)': '(comma-separated)', '(her satır: anahtar=değer)': '(one per line: key=value)',
  'Görseller aşağıdan eklenir, düzenlenir ya da kaldırılır. ⌘↵ kaydeder, Esc vazgeçer.': 'Add, edit or remove images below. ⌘↵ saves, Esc cancels.',
  'Ekran görüntüleri': 'Screenshots', 'Dosya': 'File', 'Panodan': 'Clipboard', 'Ekrandan': 'Screen',
  'Görsel yok. Dosya, pano ya da ekrandan ekleyin; düzenlerken ⌘V de olur.': 'No images. Add from a file, the clipboard or the screen; ⌘V works while editing.',
  'Gizle / pikselleştir / işaretle': 'Redact / pixelate / annotate', 'Görsel eklendi': 'Image added',
  'Görsel kaldırılsın mı?': 'Remove the image?', 'Görsel kaldırıldı': 'Image removed',
  'Görsel güncellendi; orijinal silindi': 'Image updated; the original was deleted', 'Kopyalanamadı': 'Could not copy',
  // yeni bulgu formu
  'Ne bozuk? (kısa)': "What's broken? (short)", '(virgülle; ör. ui, api)': '(comma-separated, e.g. ui, api)',
  'Görseli buraya': 'Paste the image', 'yapıştırın': 'here', '(⌘V) ya da sürükleyin': '(⌘V) or drag it in',
  'Ekrandan seç': 'Select on screen', 'Panodan al': 'From clipboard', 'Dosya seç': 'Choose file', 'Ne oldu?': 'What happened?',
  'Beklenen davranış, adımlar, bağlam': 'Expected behavior, steps, context', 'Ne olmalıydı?': 'What should have happened?',
  '(her satır: anahtar=değer, örn. ekran=sunucular)': '(one per line: key=value, e.g. screen=servers)', '⌘↵ kaydet': '⌘↵ save',
  'Yalnız PNG ve JPEG görseller eklenebilir': 'Only PNG and JPEG images can be added', 'En çok 10 görsel': 'At most 10 images',
  'Bölge seçin…': 'Select a region…', 'Okunuyor…': 'Reading…',
  // görsel düzenleyici
  'Görseli düzenle': 'Edit image', '■ Gizle': '■ Redact', 'Gizle': 'Redact', '▦ Pikselleştir': '▦ Pixelate', '▢ Kutu': '▢ Box',
  '↗ Ok': '↗ Arrow', 'T Metin': 'T Text', 'Görsele not': 'Note on image', 'ör. burası taşıyor': 'e.g. this overflows',
  'Görsel açılamadı': 'Could not open the image',
  'Bölgeyi düz renkle tamamen kapatır: token, parola, kişisel bilgi için güvenli olan budur': 'Covers the area with solid color: the safe choice for tokens, passwords and personal data',
  'Bölgeyi pikselleştirir: görünümü korur ama gizli metin için güvenli değildir (pikselleştirilmiş yazı bazen geri çözülebilir)': 'Pixelates the area: keeps the look but is not safe for secret text (pixelated text can sometimes be recovered)',
  'Dikkat çekmek için kırmızı kutu': 'Red box to draw attention', 'Sürükleyerek ok çizin': 'Drag to draw an arrow',
  'Tıklayıp kısa bir not yazın': 'Click and type a short note', 'Sürükleyerek bölge seçin. Gizli bilgi için': 'Drag to select an area. For secrets use',
  "'yi kullanın. Uygulanınca orijinal saklanmaz.": '. Once applied, the original is not kept.',
  // x-ray
  'Uygulama, pencere, adres': 'App, window, address', 'Satırı çıkar': 'Remove line', 'Görsel': 'Image',
  'TIK': 'CLICK', 'ARAYÜZ': 'UI', 'YAZI': 'TEXT', 'KARE': 'FRAME', 'NOT': 'NOTE', 'SÜREÇ': 'PROCESS', 'AĞ': 'NET', 'GÜNLÜK': 'LOG', 'DURUM': 'STATE', 'İzleme kaydı (zaman çizgisi)': 'Watch recording (timeline)', 'Uygulama': 'App', 'Pencere': 'Window', 'Adres': 'Address', 'Belge': 'Document',
  'Ekran görüntüsünün altındaki yapı; AI hatanın yerini bununla bulur. Gizli görünen değerler maskelendi. İstemediğinizin işaretini kaldırın.': 'The structure under the screenshot; the AI uses it to locate the bug. Values that look secret were masked. Untick what you do not want to include.',
  'Arayüz öğeleri için Erişilebilirlik izni gerekir (Ayarlar).': 'UI elements need the Accessibility permission (Settings).',
  // ayarlar
  'Hızlı kayıt kısayolu': 'Quick capture shortcut', 'Şu an:': 'Current:', 'Yeni kısayol kaydet': 'Record new shortcut', 'Kısayolu kapat': 'Turn off',
  'Tuşlara basın… (Esc vazgeçer)': 'Press the keys… (Esc cancels)', 'En az bir değiştirici (⌃ ⌥ ⇧ ⌘) ve harf/rakam/F tuşu': 'At least one modifier (⌃ ⌥ ⇧ ⌘) and a letter/digit/F key',
  'Kısayol kapatıldı': 'Shortcut turned off', 'Kısayol yalnız Evidence.app içinde çalışır.': 'The shortcut only works inside Evidence.app.',
  'EVIDENCE_HOTKEY tanımlı: buradaki değişiklik bir sonraki açılışta onun yerine geçmez.': 'EVIDENCE_HOTKEY is set: a change here does not replace it at the next launch.',
  'Oturum açılışında başlat': 'Open at login', 'Mac açılınca Evidence menü çubuğunda başlasın': 'Start Evidence in the menu bar when the Mac starts',
  "Onay bekliyor: Sistem Ayarları › Genel › Giriş Öğeleri'nde Evidence'ı açın": 'Awaiting approval: turn on Evidence in System Settings › General › Login Items',
  'Yalnız Evidence.app içinde (macOS 13+)': 'Only inside Evidence.app (macOS 13+)', 'AI bağlantıları': 'AI connections',
  "Eski sürüm: Claude Code'da /mcp ile yeniden bağlanın ya da yeni oturum açın.": 'Old version: reconnect with /mcp in Claude Code or start a new session.',
  'Şu an bağlı AI oturumu yok. Bağlamak için: evidence link -repo <proje klasörü>': 'No AI session connected. To connect: evidence link -repo <project folder>',
  'X-ray: Erişilebilirlik izni': 'X-ray: Accessibility permission', 'İzin ver': 'Grant',
  'Verildi: x-ray bölgedeki arayüz öğelerini (düğme, metin, HTML kimliği/sınıfı) okur. macOS bu izni uygulama başına verebilir; izlemek istediğiniz uygulamaya da izin verin.': 'Granted: x-ray reads the UI elements in the region (buttons, text, HTML id/class). macOS may grant this per app; also allow the app you want to watch.',
  'Verilmedi: x-ray yalnız uygulama, pencere ve görüntüdeki yazıları içerir.': 'Not granted: x-ray only includes the app, the window and the text in the image.',
  "Çalışmıyor: macOS izni açık gösteriyor ama öğeleri okutmuyor. Erişilebilirlik ayarlarında Evidence'a izlemek istediğiniz uygulama için izin verin.": 'Not working: macOS shows the permission as on but refuses to let Evidence read elements. In Accessibility settings, allow Evidence for the app you want to watch.',
  'Yalnız Evidence.app içinde.': 'Only inside Evidence.app.',
  "Ayarlar'da Evidence'ı açın; uygulamayı yeniden başlatmak gerekebilir.": 'Turn on Evidence in Settings; you may need to relaunch the app.',
  'Dil / Language': 'Dil / Language', 'Türkçe': 'Türkçe', 'English': 'English', // dil adları kendi dilinde
  // proje ayarları
  'İzleme sürüyor: Kaydet bulguyu kaydedip izlemeyi bitirir, Vazgeç izlemeye döner': 'Watch is running: Save saves the finding and ends the watch, Cancel goes back to watching',
  'Yeniden adlandır': 'Rename', 'Proje ekle': 'Add project', 'Seç…': 'Choose…', 'Ekle': 'Add', '~/Developer/proje': '~/Developer/project',
  "(isteğe bağlı; AI'a bağlamak ve yeniden adlandırmak için)": '(optional; to connect the AI and to rename)',
  "Klasör seçici yalnız Evidence.app içinde; yolu yazın": 'The folder picker only works in Evidence.app; type the path',
  'Ad klasördeki .evidence.json dosyasından alındı.': 'The name comes from .evidence.json in the folder.',
  'Ad klasör adından önerildi; değiştirebilirsiniz.': 'The name is suggested from the folder name; you can change it.', 'Proje adı gerekli': 'A project name is required', 'Proje klasörü': 'Project folder', 'Komut kopyalandı': 'Command copied',
  'Proje klasörü kaydedildi': 'Project folder saved', 'Klasör bağı kaldırıldı': 'Folder link removed', 'Yeniden adlandırıldı': 'Renamed',
  'Küçük harf, rakam, . _ - (en çok 40). Bulgular, çöpteki bulgular ve bağlı klasördeki .evidence.json yeni ada geçer.': 'Lowercase letters, digits, . _ - (up to 40). Findings, trashed findings and .evidence.json in the linked folder move to the new name.',
  '/Users/…/proje ya da ~/Developer/proje': '/Users/…/project or ~/Developer/project',
  "AI'a bağlamak için bu komutu terminalde çalıştırın (önce yazılacak dosyaları gösterir, onay ister):": 'To connect the AI, run this in a terminal (it shows the files it will write and asks first):',
  'Projenin kod klasörü. evidence link bunu kendisi kaydeder; yeniden adlandırmada oradaki .evidence.json da güncellenir.': "The project's code folder. evidence link saves it by itself; renaming also updates .evidence.json there.",
  "Açık AI oturumları eski adla çalışmaya devam eder: Claude Code'da /mcp ile yeniden bağlanın. Proje adını kendisi gönderen adaptörler (ör. KeyLab \"keylab\") eski adla yeni bir proje açar.": 'Open AI sessions keep using the old name: reconnect with /mcp in Claude Code. Adapters that send their own project name (e.g. KeyLab "keylab") will create a new project with the old name.',
  // izin ve oturum
  'İzin var': 'Permission granted', "Ayarlar'da Evidence'ı açın, sonra \"Yeniden başlat\"": 'Turn on Evidence in Settings, then "Relaunch"',
  'Yeniden başlatılıyor…': 'Relaunching…', 'Ekrandan seçmek için ekran kaydı izni gerekli': 'Screen recording permission is needed to select on screen',
  'Oturum düştü; uygulamayı yeniden başlatın': 'Session expired; relaunch the app',
  'Doğrulanan ve yapılmayacak bulgular "Tümü"nden kalkar, "Arşiv" sekmesinde durur. Yeniden açılan bulgu arşivden çıkar.': 'Verified and won\'t-fix findings leave "All" and stay in the "Archive" tab. A reopened finding leaves the archive.',
  // sunucudan gelen hatalar (Go)
  'bulgu bulunamadı': 'finding not found', 'proje bulunamadı': 'project not found', 'bu adla bir proje zaten var': 'a project with this name already exists',
  'geçersiz proje adı (küçük harf, rakam, . _ -; en çok 40)': 'invalid project name (lowercase letters, digits, . _ -; up to 40)',
  'oluşturuldu': 'created', 'arşivlendi': 'archived', 'arşivden çıkarıldı': 'unarchived', 'çöpten geri alındı': 'restored from the trash',
  'panoda görsel yok': 'no image on the clipboard', 'ekran görüntüsü iptal edildi': 'screenshot cancelled',
};

const FIELDS = { 'başlık': 'title', 'açıklama': 'description', 'beklenen': 'expected', 'adımlar': 'steps', 'bağlam': 'context', 'öncelik': 'priority', 'etiketler': 'tags' };
const REASONS = { 'gizleme': 'redaction', 'pikselleştirme': 'pixelation', 'işaretleme': 'annotation' };

const patterns = [
  // geçmişteki sistem notları (store paketi; bkz. i18ndata.js isSystemNote)
  [/^düzenlendi: (.+)$/, (m, f) => 'edited: ' + f.split(', ').map((x) => FIELDS[x] || x).join(', ')],
  [/^görsel eklendi: /, 'image added: '], [/^görsel kaldırıldı: /, 'image removed: '], [/^görsel düzenlendi: /, 'image edited: '],
  [/^(image edited: .+) \(([a-zçğıöşü, ]+)\)$/, (m, h, r) => h + ' (' + r.split(', ').map((x) => REASONS[x] || x).join(', ') + ')'],
  [/, commit'lenmemiş değişiklikli\)$/, ', uncommitted changes)'], // sürüm satırı (evidence.Build)
  [/^Kısayol çalışmıyor: /, 'Shortcut not working: '], [/^Hızlı kayıt: /, 'Quick capture: '],
  [/global kısayol yalnız pencereli uygulamada \(Evidence\.app\)/, 'the global shortcut only works in the windowed app (Evidence.app)'],
  [/^(\d+) dk önce$/, '$1 min ago'], [/^(\d+) sa önce$/, '$1 h ago'], [/^(\d+) gün önce$/, '$1 days ago'],
  [/^(\d+) aktif, (\d+) onay bekliyor, toplam (\d+)$/, '$1 active, $2 awaiting verification, $3 total'],
  [/ · AI kaydetti · /, ' · recorded by AI · '], [/ · sen kaydettin · /, ' · recorded by you · '], [/^· arşivde$/, '· archived'],
  [/^#(\d+) düzenleniyor$/, 'Editing #$1'], [/^#(\d+) çöpe taşınsın mı\?$/, 'Move #$1 to the trash?'], [/^#(\d+) çöpe taşındı$/, '#$1 moved to the trash'],
  [/^"([\s\S]*)"\nÇöpten geri alabilirsiniz\. AI artık bu bulguyu görmez\.$/, '"$1"\nYou can restore it from the trash. The AI will no longer see this finding.'],
  [/^#(\d+) arşivlendi$/, '#$1 archived'], [/^#(\d+) arşivden çıkarıldı$/, '#$1 unarchived'],
  [/^(.+) #(\d+) geri alındı$/, '$1 #$2 restored'], [/^(.+) #(\d+) kalıcı silinsin mi\?$/, 'Delete $1 #$2 permanently?'],
  [/^(.*?)#(\d+) kaydedildi$/, '$1#$2 saved'],
  [/^#(\d+) → (.+)$/, (m, id, st) => `#${id} → ${exact[st] || st}`], // durum değişikliği bildirimi
  [/^"([\s\S]*)" ve (\d+) görseli diskten silinir\. Bu geri alınamaz\.$/, '"$1" and its $2 image(s) are deleted from disk. This cannot be undone.'],
  [/^Çöpteki (\d+) bulgu kalıcı silinsin mi\?$/, 'Delete $1 finding(s) in the trash permanently?'],
  [/^(\d+) bulgu kalıcı silindi$/, '$1 finding(s) deleted permanently'], [/^(\d+) bulgu arşivlendi$/, '$1 finding(s) archived'],
  [/^(.+): kapanmış bulgular arşivlensin mi\?$/, '$1: archive closed findings?'],
  [/^(.+) diskten silinir\.$/, '$1 is deleted from disk.'], [/^(.+) Markdown olarak kopyalandı$/, '$1 copied as Markdown'],
  [/^"(.+)" etiketiyle ara$/, 'Search tag "$1"'], [/^Öncelik: Yüksek$/, 'Priority: High'], [/^Öncelik: Düşük$/, 'Priority: Low'],
  [/^Kısayol: (.+)$/, 'Shortcut: $1'], [/^⚠ (\d+) AI bağlantısı eski sürümde$/, '⚠ $1 AI connection(s) on an old version'],
  [/^ · (.+) · (\d\d:\d\d)'den beri$/, ' · $1 · since $2'],
  [/^Bağlam satırı anahtar=değer olmalı: (.+)$/, 'Context lines must be key=value: $1'],
  [/^X-ray: /, 'X-ray: '], [/(\d+) öğe/g, '$1 elements'], [/(\d+) satır yazı/g, '$1 lines of text'], [/(\d+) satır/g, '$1 lines'],
  [/^Arayüz öğeleri \((\d+)\)$/, 'UI elements ($1)'], [/^Zaman çizgisi \((\d+)\)$/, 'Timeline ($1)'], [/(\d+) olay/g, '$1 events'], [/^Görüntüdeki yazılar \((\d+)\)$/, 'Text in the image ($1)'],
  [/^(\d+) bulgu, (\d+) görsel, (.+?)(?:; çöpte (\d+) bulgu, (.+))?$/, (m, a, b, c, d, e) => `${a} findings, ${b} images, ${c}${d ? `; ${d} in trash, ${e}` : ''}`],
  [/^Yeniden adlandırıldı; (.+) güncellendi$/, 'Renamed; $1 updated'],
  [/^"(.+)" projesi eklendi$/, 'Project "$1" added'],
  [/^"(.+)" adlı proje zaten var; başka bir ad yazın ya da kenar çubuğundan seçin\.$/, 'A project named "$1" already exists; type another name or pick it in the sidebar.'], [/^Yeniden adlandırıldı\. (.+)$/, 'Renamed. $1'],
  // yeniden adlandırma uyarıları (store.relinkRepo)
  [/bağlı klasörde \.evidence\.json yok; AI bu klasörde projeyi klasör adından bulur/, 'the linked folder has no .evidence.json; the AI finds the project by the folder name there'],
  [/ başka bir projeyi gösteriyor \((.+)\); değiştirilmedi/, ' points to another project ($1); left unchanged'],
  [/ bozuk; elle düzeltin/, ' is corrupt; fix it by hand'], [/ okunamadı: /, ' could not be read: '], [/ yazılamadı: /, ' could not be written: '],
  [/^geçersiz girdi: /, 'invalid input: '], [/: başlık gerekli$/, ': a title is required'], [/: başlık boş olamaz$/, ': title cannot be empty'],
  [/: yalnız PNG ve JPEG desteklenir$/, ': only PNG and JPEG are supported'], [/: proje klasörü mutlak yol olmalı$/, ': the project folder must be an absolute path'],
  [/: (.+) bir klasör değil$/, ': $1 is not a folder'], [/: yeni ad eskisiyle aynı$/, ': the new name is the same as the old one'],
];

export const EN = { exact, patterns };
