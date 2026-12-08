# Changelog

Setiap versi BITS dicatat di sini, yang terbaru di atas. Nomor versinya
mengikuti semantic versioning: versi major berubah kalau sebuah aturan
dibuang atau diubah sehingga teks yang tadinya lolos jadi ditandai; versi
minor berubah kalau ada aturan atau kata baru di daftar; versi patch
berubah untuk perbaikan teks dan check yang tidak mengubah hasil.

## 0.1.0 (2026-12-09)

Versi pertama, masih draft.

- Lima belas aturan, BITS-1 sampai BITS-15, di `ATURAN.md`, masing-masing
  dengan contoh yang perlu diperbaiki, contoh yang sudah pas, dan alasannya.
- Daftar istilah di `ISTILAH.md`.
- `aturan.json` memuat batas dan daftar kata yang dibaca check.
- Check `bits` dalam Go (`bits.go`) dengan test-nya: panjang kalimat, pasif
  dengan "oleh", ungkapan, kata pengisi, istilah kaku, jumlah "yang" dan
  rangkaian kata benda.
