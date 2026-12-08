# Bahasa Indonesia Teknik Sederhana (BITS)

BITS adalah standar menulis teks teknis dalam bahasa Indonesia yang
sederhana, jelas dan wajar: requirement, spesifikasi, laporan, slide dan
pesan kerja. BITS adalah pasangan bahasa Indonesia untuk gaya Simplified
Technical English, dan terinspirasi dari ASD-STE100. Aturannya ditulis
sendiri; teks ASD-STE100 dan kamusnya tidak disalin.

Status: versi 0.1.0, draft. Aturan dan daftarnya masih bisa berubah.

*In English:* BITS is a writing standard for technical text in Indonesian,
the Indonesian counterpart of Simplified Technical English. It holds the
rules (in Indonesian) and a list of technical terms as Indonesian engineers
say them. It also holds a check in Go that finds the rules a program can
measure. Every finding is a warning, never an error.

## Isi folder

| File | Isi |
|---|---|
| `ATURAN.md` | Lima belas aturan, masing-masing dengan contoh yang perlu diperbaiki, contoh yang sudah pas, dan alasannya; daftar aturan yang dicek mesin dan yang dinilai orang. |
| `ISTILAH.md` | Daftar istilah teknis dengan bentuk yang dipakai dan terjemahan kaku yang dihindari. |
| `aturan.json` | Batas dan daftar kata yang dibaca check: batas kata, ungkapan, kata pengisi, istilah kaku, kata tugas. |
| `bits.go`, `bits_test.go` | Check dalam Go, hanya memakai standard library, dengan test-nya. |
| `VERSION`, `CHANGELOG.md` | Versi BITS dan catatan perubahannya. |
| `LICENSE`, `NOTICE` | Lisensi Apache 2.0 dan catatannya. |

## Yang dicek mesin

Check `bits` membaca teks per kalimat dan menandai:

- kalimat instruksi lebih dari 20 kata, atau deskripsi lebih dari 25 kata
  (BITS-1);
- pasif yang menyebut pelakunya dengan "oleh" (BITS-4);
- istilah kaku dari daftar (BITS-7);
- ungkapan dari daftar (BITS-8);
- kata pengisi dari daftar (BITS-9);
- lebih dari dua "yang" dalam satu kalimat (BITS-10);
- rangkaian lebih dari empat kata benda (BITS-11).

Aturan lain dinilai orang. `ATURAN.md` menyebut daftar lengkapnya.

## Memakai check-nya

Package Go di folder ini bernama `bits`:

```go
for _, f := range bits.Findings(text, bits.KindDescription) {
	fmt.Println(f) // misalnya: kalimat 1 punya 27 kata, lebih dari 25 untuk deskripsi
}
```

- `Findings(text, kind)` memberi satu baris untuk setiap temuan, kalimat
  demi kalimat. `kind` adalah `instruction` atau `description`.
- `Score(text)` menghitung kata penanda bahasa Indonesia. Tool yang membaca
  teks dalam dua bahasa membandingkannya dengan hitungan bahasa lain untuk
  memilih standar per teks.
- `Sentences(text)` memecah teks jadi kalimat seperti yang dibaca check.
- `Current()` memberi isi `aturan.json`.
- `Hint` adalah saran singkat untuk ditampilkan setelah temuan.

Test-nya dijalankan dengan `go test .` di folder ini.

## SpecArch memakai BITS

SpecArch memakai BITS untuk teks spesifikasi yang ditulis dalam bahasa
Indonesia. Di file spesifikasi, `info.writingStandard: bits` membuat
`specarch validate` memeriksa teksnya dengan BITS. Proyek yang teksnya
campuran Inggris dan Indonesia menulis `writingStandard: [ste, bits]`, dan
setiap teks diperiksa dengan standar bahasanya. Temuan BITS muncul sebagai
peringatan `writing_standard`, tidak pernah sebagai error.

## Folder publik

Folder ini ada di dalam repository SpecArch, yang publik. Semua isi folder
ini publik selama masih di sana. Folder ini tidak bergantung pada kode
SpecArch lain, supaya nanti bisa dipindah ke repository sendiri dengan
`git subtree split`. Folder ini sengaja belum punya `go.mod`: module di
dalam module butuh baris `replace`, dan `go install` dengan versi menolak
module yang punya baris itu. Saat pindah, repository baru menambah `go.mod`
dengan module path barunya. SpecArch lalu mengganti import di
`internal/validate/writing.go` dan path `aturan.json` di
`swift/embed-schemas.sh`.

## Lisensi

Apache License 2.0; lihat `LICENSE` dan `NOTICE`.
