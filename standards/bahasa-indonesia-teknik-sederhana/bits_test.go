package bits

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestSentences(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"dua kalimat", "Validator membaca file-nya. Lalu ia menulis laporan.", []string{"Validator membaca file-nya.", "Lalu ia menulis laporan."}},
		{"singkatan tidak mengakhiri kalimat", "Siapkan server, database, dll. sebelum deploy. Lalu cek log.", []string{"Siapkan server, database, dll. sebelum deploy.", "Lalu cek log."}},
		{"nomor versi tidak mengakhiri kalimat", "Versi 1.8.4 sudah rilis. Selesai.", []string{"Versi 1.8.4 sudah rilis.", "Selesai."}},
		{"titik di dalam kutipan tidak mengakhiri kalimat", `Catatannya "loan ditutup. Cek lagi." Lalu selesai.`, []string{`Catatannya "loan ditutup. Cek lagi."`, "Lalu selesai."}},
		{"butir daftar memulai kalimat", "Langkah:\n- buka file-nya\n- cek isinya", []string{"Langkah:", "buka file-nya", "cek isinya"}},
		{"kode dan tabel dilewati", "Sebelum.\n```\nkode. di sini.\n```\n| a | b |\nSesudah.", []string{"Sebelum.", "Sesudah."}},
	}
	for _, c := range cases {
		if got := Sentences(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: Sentences(%q) = %q, want %q", c.name, c.text, got, c.want)
		}
	}
}

func TestFindings(t *testing.T) {
	long := kalimat(26)
	cases := []struct {
		name string
		text string
		kind string
		want []string
	}{
		{"kalimat pendek dan aktif", "Tim support mengecek log setiap pagi.", KindDescription, nil},
		{"26 kata di deskripsi", long, KindDescription, []string{"kalimat 1 punya 26 kata, lebih dari 25 untuk deskripsi"}},
		{"21 kata di instruksi", kalimat(21), KindInstruction, []string{"kalimat 1 punya 21 kata, lebih dari 20 untuk instruksi"}},
		{"20 kata di instruksi", kalimat(20), KindInstruction, nil},
		{"pasif dengan oleh", "Laporan harian dikirim oleh sistem.", KindDescription, []string{`kalimat 1 pakai pasif dengan oleh ("dikirim oleh"); tulis pelakunya di depan, atau buang oleh kalau pelakunya tidak penting`}},
		{"pasif dengan satu kata di antaranya", "Data Diproses Langsung Oleh worker.", KindDescription, []string{`kalimat 1 pakai pasif dengan oleh ("diproses langsung oleh"); tulis pelakunya di depan, atau buang oleh kalau pelakunya tidak penting`}},
		{"pasif istilah Inggris dengan tanda hubung", "Requirement ini di-review oleh tim QA.", KindDescription, []string{`kalimat 1 pakai pasif dengan oleh ("di-review oleh"); tulis pelakunya di depan, atau buang oleh kalau pelakunya tidak penting`}},
		{"pasif ter- dengan oleh", "Error itu terdeteksi oleh monitoring.", KindDescription, []string{`kalimat 1 pakai pasif dengan oleh ("terdeteksi oleh"); tulis pelakunya di depan, atau buang oleh kalau pelakunya tidak penting`}},
		{"pasif tanpa oleh dibiarkan", "Data nasabah disimpan selama lima tahun.", KindDescription, nil},
		{"oleh karena bukan pelaku", "Job dihentikan oleh karena timeout.", KindDescription, nil},
		{"di sebagai kata depan bukan pasif", "Log ada di server oleh admin.", KindDescription, nil},
		{"koma menutup klausa", "File dihapus, oleh sebab itu backup perlu dicek.", KindDescription, nil},
		{"oleh sebab bukan pelaku", "File dihapus oleh sebab itu backup perlu dicek.", KindDescription, nil},
		{"ungkapan", "Jangan cari kambing hitam. Kita perlu on the same page dulu.", KindDescription, []string{
			`kalimat 1 pakai ungkapan "kambing hitam"; tulis dengan kata biasa`,
			`kalimat 2 pakai ungkapan "on the same page"; tulis dengan kata biasa`}},
		{"ungkapan di dalam kata bukan ungkapan", "Kolom jamkaret tetap dibaca.", KindDescription, nil},
		{"kata pengisi dengan gantinya", "Dalam rangka UAT, siapkan data uji.", KindInstruction, []string{`kalimat 1 pakai kata pengisi "dalam rangka"; ganti dengan "untuk"`}},
		{"kata pengisi yang dibuang", "Adapun jadwal deploy ada di kalender.", KindDescription, []string{`kalimat 1 pakai kata pengisi "adapun"; buang saja`}},
		{"istilah kaku", "Buka laman itu di peramban lalu cek surel.", KindInstruction, []string{
			`kalimat 1 pakai istilah "peramban"; di tim biasanya disebut "browser"`,
			`kalimat 1 pakai istilah "surel"; di tim biasanya disebut "email"`}},
		{"tiga yang", "Data yang dikirim worker yang baru ke service yang lama gagal.", KindDescription, []string{"kalimat 1 punya 3 kata yang, lebih dari 2; pecah jadi dua kalimat"}},
		{"dua yang dibiarkan", "Data yang dikirim ke service yang lama sudah aman.", KindDescription, nil},
		{"rangkaian kata benda", "Sistem informasi manajemen data nasabah sudah live.", KindDescription, []string{`kalimat 1 punya rangkaian 5 kata benda ("Sistem informasi manajemen data nasabah"); sambungkan dengan untuk, dari atau milik`}},
		{"empat kata benda dibiarkan", "Laporan transaksi harian cabang sudah siap.", KindDescription, nil},
		{"nama dengan huruf besar memutus rangkaian", "Data nasabah Kantor Cabang Utama laporan bulanan dicek.", KindDescription, nil},
		{"koma memutus rangkaian", "Siapkan server, database, cache, queue, storage dan log.", KindInstruction, nil},
		{"kata kerja perintah di awal instruksi bukan kata benda", "Salin file konfigurasi server production.", KindInstruction, nil},
		{"kata kerja perintah sesudah jangan bukan kata benda", "Jangan salin file konfigurasi server production.", KindInstruction, nil},
		{"kata kerja perintah sesudah lalu bukan kata benda", "Lalu salin file konfigurasi server production.", KindInstruction, nil},
		{"kata kerja perintah sesudah dua kata tugas bukan kata benda", "Setelah itu salin file konfigurasi server production.", KindInstruction, nil},
		{"deskripsi tidak melewati kata sesudah kata tugas", "Lalu salin file konfigurasi server production.", KindDescription, []string{`kalimat 1 punya rangkaian 5 kata benda ("salin file konfigurasi server production"); sambungkan dengan untuk, dari atau milik`}},
		{"kata pertama deskripsi tetap dihitung", "Salin file konfigurasi server production.", KindDescription, []string{`kalimat 1 punya rangkaian 5 kata benda ("Salin file konfigurasi server production"); sambungkan dengan untuk, dari atau milik`}},
		{"butir daftar instruksi dengan huruf kecil", "Langkah:\n- simpan backup database cabang tiga bulan\n- hapus cache browser user lama", KindInstruction, nil},
		{"rangkaian sesudah kata kerja perintah tetap dihitung", "Cek sistem informasi manajemen data nasabah.", KindInstruction, []string{`kalimat 1 punya rangkaian 5 kata benda ("sistem informasi manajemen data nasabah"); sambungkan dengan untuk, dari atau milik`}},
		{"kata tugas dan bilangan memutus rangkaian", "Kata benda maksimal empat kata. Tulis kalimat perintah tanpa sapaan biasanya.", KindDescription, nil},
		{"kata kerja memutus rangkaian", "Tim support memeriksa data nasabah cabang harian.", KindDescription, nil},
		{"kutipan adalah sebutan", `Jangan tulis "dalam rangka" atau "kambing hitam" di dokumen.`, KindInstruction, nil},
		{"kata di kutipan tetap dihitung", `"` + kalimat(26) + `"`, KindDescription, []string{"kalimat 1 punya 26 kata, lebih dari 25 untuk deskripsi"}},
		{"semua temuan berurutan", long + " Data dikirim oleh worker.", KindDescription, []string{
			"kalimat 1 punya 26 kata, lebih dari 25 untuk deskripsi",
			`kalimat 2 pakai pasif dengan oleh ("dikirim oleh"); tulis pelakunya di depan, atau buang oleh kalau pelakunya tidak penting`}},
	}
	for _, c := range cases {
		if got := Findings(c.text, c.kind); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: Findings(%q) = %q, want %q", c.name, c.text, got, c.want)
		}
	}
}

// kalimat makes a sentence of n words with no chain of nouns: "data" and
// "ke" in turn, and a full stop.
func kalimat(n int) string {
	w := make([]string, n)
	for i := range w {
		w[i] = "data"
		if i%2 == 1 {
			w[i] = "ke"
		}
	}
	return strings.Join(w, " ") + "."
}

func TestScore(t *testing.T) {
	cases := []struct {
		text string
		want int
	}{
		{"Validator membaca file yang dikirim dari server.", 2},
		{"The validator reads the file.", 0},
		{"Data ini tidak dihapus, dan backup-nya ada di storage.", 5},
		{"", 0},
	}
	for _, c := range cases {
		if got := Score(c.text); got != c.want {
			t.Errorf("Score(%q) = %d, want %d", c.text, got, c.want)
		}
	}
}

// TestListsInDocuments keeps the documents and aturan.json in step: every
// phrase the check finds is named in ATURAN.md, and every stiff term is a
// row of ISTILAH.md with the form to use.
func TestListsInDocuments(t *testing.T) {
	aturan, err := os.ReadFile("ATURAN.md")
	if err != nil {
		t.Fatal(err)
	}
	istilah, err := os.ReadFile("ISTILAH.md")
	if err != nil {
		t.Fatal(err)
	}
	r := Current()
	for _, p := range append(append([]string{}, r.Idioms...), phraseTexts(r.Fillers)...) {
		if !strings.Contains(string(aturan), "`"+p+"`") {
			t.Errorf("ATURAN.md does not name %q of aturan.json", p)
		}
	}
	for _, p := range r.StiffTerms {
		if !strings.Contains(string(istilah), "| "+p.Use+" |") || !strings.Contains(string(istilah), p.Text) {
			t.Errorf("ISTILAH.md has no row for %q with the form %q", p.Text, p.Use)
		}
	}
}

// TestDocumentsFollowTheRules runs the check over the folder's own
// documents. A sentence that starts with a quote is an example, and the
// wrong examples of ATURAN.md break a rule on purpose, so it is left out.
func TestDocumentsFollowTheRules(t *testing.T) {
	for _, name := range []string{"README.md", "CHANGELOG.md", "ATURAN.md", "ISTILAH.md"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range Sentences(string(b)) {
			if strings.HasPrefix(s, `"`) || strings.HasPrefix(s, "\u201C") {
				continue
			}
			for _, f := range Findings(s, KindDescription) {
				t.Errorf("%s: %s: %q", name, f, s)
			}
		}
	}
}

// TestVersionInChangelog keeps VERSION and the newest CHANGELOG.md entry
// the same.
func TestVersionInChangelog(t *testing.T) {
	v, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatal(err)
	}
	log, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	version := strings.TrimSpace(string(v))
	for _, line := range strings.Split(string(log), "\n") {
		if strings.HasPrefix(line, "## ") {
			if !strings.HasPrefix(line, "## "+version+" ") && line != "## "+version {
				t.Errorf("the newest CHANGELOG.md entry is %q, VERSION is %s", line, version)
			}
			return
		}
	}
	t.Errorf("CHANGELOG.md has no entry")
}
