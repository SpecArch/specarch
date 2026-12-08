# Aturan Bahasa Indonesia Teknik Sederhana (BITS)

BITS adalah standar menulis teks teknis dalam bahasa Indonesia: requirement,
spesifikasi, laporan, slide dan pesan kerja. Tujuannya satu: teksnya cepat
dibaca, sulit disalahpahami, dan terdengar seperti omongan rekan satu tim.

BITS terinspirasi dari gaya Simplified Technical English (ASD-STE100). Semua
aturan di sini ditulis ulang dengan kata-kata sendiri. Teks ASD-STE100 dan
kamusnya tidak disalin, karena punya lisensi sendiri.

Setiap aturan punya empat bagian: aturan singkatnya, contoh yang perlu
diperbaiki, contoh yang sudah pas, dan alasannya. Kolom **Dicek** bilang
siapa yang menilai: mesin (check `bits`), sebagian oleh mesin, atau orang.
Semua contoh di sini dibuat-buat, tidak diambil dari proyek mana pun.

## Ringkasan

| No | Aturan | Dicek |
|---|---|---|
| BITS-1 | Kalimat pendek: instruksi maksimal 20 kata, deskripsi maksimal 25 kata | mesin |
| BITS-2 | Satu ide per kalimat | orang |
| BITS-3 | Instruksi pakai kalimat perintah | orang |
| BITS-4 | Kalimat aktif kalau pelakunya penting; pasif tanpa "oleh" kalau pelakunya tidak penting | sebagian |
| BITS-5 | Ceritakan situasinya, bukan salah siapa | orang |
| BITS-6 | Satu istilah untuk satu hal, dan istilah yang sama terus | orang |
| BITS-7 | Pakai istilah yang biasa dipakai tim, bukan terjemahan kaku | sebagian |
| BITS-8 | Tanpa ungkapan, peribahasa dan kiasan | sebagian |
| BITS-9 | Tanpa kata pengisi dan kata yang dobel makna | sebagian |
| BITS-10 | Maksimal dua "yang" dalam satu kalimat | mesin |
| BITS-11 | Rangkaian kata benda maksimal empat kata | sebagian |
| BITS-12 | Langkah, pilihan dan perbandingan pakai daftar atau tabel | orang |
| BITS-13 | Nama teknis ditulis persis seperti di kode dan tool | orang |
| BITS-14 | Imbuhan Indonesia untuk kata Inggris pakai tanda hubung | orang |
| BITS-15 | Satu kata sapaan untuk pembaca dalam satu dokumen | orang |

## BITS-1 Kalimat pendek

**Aturan.** Satu kalimat instruksi maksimal 20 kata. Satu kalimat deskripsi
maksimal 25 kata. Instruksi menyuruh orang melakukan sesuatu, misalnya satu
langkah. Deskripsi menjelaskan sesuatu yang ada.

**Perlu diperbaiki.** "Sebelum deploy ke production, pastikan semua
migration sudah dijalankan di staging dan hasilnya sudah dicek oleh QA
lalu catat nomor versinya di release note supaya tim support tahu."

**Sudah pas.** "Jalankan semua migration di staging. Minta QA cek hasilnya.
Catat nomor versi di release note. Lalu deploy ke production."

**Alasan.** Kalimat panjang memaksa pembaca mengingat banyak hal sekaligus.
Pembaca yang lagi buru-buru akan melewatkan bagian tengah. Batas katanya
sama dengan Simplified Technical English. Bahasa Indonesia tidak punya
article, jadi satu ide biasanya butuh kata yang sama atau lebih sedikit.

**Dicek.** Mesin menghitung kata per kalimat. Kode di dalam backtick dihitung
satu kata. Kalimat di dalam tanda kutip tetap dihitung katanya.

## BITS-2 Satu ide per kalimat

**Aturan.** Tulis satu ide dalam satu kalimat. Kalau ada "dan", "serta" atau
"sedangkan" yang menyambung dua hal berbeda, pecah jadi dua kalimat.

**Perlu diperbaiki.** "Batas login gagal adalah lima kali dan password
harus diganti setiap 90 hari."

**Sudah pas.** "Akun terkunci setelah lima kali login gagal. User mengganti
password setiap 90 hari."

**Alasan.** Satu ide per kalimat membuat setiap kalimat bisa di-review,
disetujui atau ditolak sendiri-sendiri.

**Dicek.** Orang. Mesin tidak bisa tahu apakah dua hal itu satu ide.

## BITS-3 Instruksi pakai kalimat perintah

**Aturan.** Instruksi ditulis sebagai perintah langsung: kata kerja di depan.

**Perlu diperbaiki.** "File konfigurasi sebaiknya di-backup terlebih dahulu
sebelum proses upgrade dilakukan."

**Sudah pas.** "Backup file konfigurasi. Lalu jalankan upgrade."

**Alasan.** Pembaca langsung tahu apa yang harus dikerjakan. Kata
"sebaiknya" membuat pembaca ragu apakah langkah itu wajib.

**Dicek.** Orang.

## BITS-4 Kalimat aktif kalau pelakunya penting

**Aturan.** Kalau pelakunya penting, tulis pelakunya di depan sebagai
kalimat aktif. Kalau pelakunya tidak penting, pasif tanpa "oleh" boleh
dipakai. Hindari pasif yang menyebut pelakunya dengan "oleh".

**Perlu diperbaiki.** "Laporan rekonsiliasi dikirim oleh scheduler setiap
jam 06.00."

**Sudah pas.** "Scheduler mengirim laporan rekonsiliasi setiap jam 06.00."
Atau, kalau pelakunya tidak penting: "Laporan rekonsiliasi dikirim setiap
jam 06.00."

**Alasan.** Pasif dengan "oleh" lebih panjang dan menaruh pelakunya di
belakang. Pasif tanpa pelaku itu wajar dalam bahasa Indonesia ("data
disimpan lima tahun"), dan sering jadi cara paling halus untuk cerita
situasi tanpa menunjuk orang (BITS-5). Jadi BITS tidak melarang awalan
di- dan ter-.

**Dicek.** Sebagian. Mesin mencari kata ber-awalan di- atau ter- (juga
di-review, ter-cover), paling jauh satu kata, lalu "oleh". "Oleh karena"
artinya "karena", jadi tidak dihitung. Pasif tanpa "oleh" dinilai orang.

## BITS-5 Ceritakan situasinya, bukan salah siapa

**Aturan.** Tulis apa yang terjadi dan apa yang membantu. Jangan menulis
kesalahan sebagai sifat sebuah peran, tim atau customer. Nadanya lembut,
isinya tetap jelas dan langsung.

**Perlu diperbaiki.** "Tim QA tidak pernah membaca requirement dengan
teliti, jadi banyak bug lolos ke production."

**Sudah pas.** "Beberapa requirement belum ter-cover di test case, karena
jadwal UAT cukup padat. Tiga bug lolos ke production. Review test case
bersama sebelum UAT bisa membantu."

**Alasan.** Pembaca Indonesia peka terhadap kalimat yang menyalahkan.
Teks yang terasa menyalahkan membuat orang membela diri, bukan memperbaiki
masalah. Faktanya tetap ditulis lengkap: apa, berapa, dan langkah
berikutnya.

**Dicek.** Orang. Mesin hanya menandai ungkapan yang biasa dipakai untuk
menyalahkan, seperti `kambing hitam` dan `cuci tangan` (BITS-8).

## BITS-6 Satu istilah untuk satu hal

**Aturan.** Pilih satu istilah untuk satu hal. Pakai istilah yang sama di
seluruh dokumen. Jangan ganti-ganti supaya terdengar bervariasi.

**Perlu diperbaiki.** "Nasabah mengisi form. Setelah itu klien menunggu
approval. Customer dapat notifikasi."

**Sudah pas.** "Nasabah mengisi form. Lalu nasabah menunggu approval.
Nasabah dapat notifikasi."

**Alasan.** Tiga kata berbeda membuat pembaca bertanya: apakah ini tiga
orang yang berbeda?

**Dicek.** Orang. Glossary proyek menyebut istilah yang dipakai.

## BITS-7 Istilah yang biasa dipakai tim

**Aturan.** Pakai kata yang dipakai rekan kerja saat rapat. Istilah Inggris
yang populer tetap dipakai: deploy, requirement, review, UAT, release,
margin. Jangan paksa terjemahan kamus yang terdengar kaku. `ISTILAH.md`
memuat daftar istilah yang umum.

**Perlu diperbaiki.** "Lakukan penggelaran ke peladen produksi, lalu kirim
surel ke tim terkait."

**Sudah pas.** "Deploy ke server production, lalu kirim email ke tim
terkait."

**Alasan.** Terjemahan kaku membuat pembaca berhenti untuk menerjemahkan
balik di kepala. Teks juga jadi terdengar seperti hasil mesin.

**Dicek.** Sebagian. Mesin menandai istilah kaku yang tidak punya arti
lain. Daftarnya ada di kolom **Hindari** di `ISTILAH.md`: `daring`, `gawai`, `kuki`,
`luring`, `pangkalan data`, `peladen`, `penggelaran`, `peramban`,
`perangkat tengah`, `pranala`, `salindia`, `surel`, `tetikus`. Kata yang
punya arti biasa juga, seperti "tertutup" ("rapat tertutup") atau "kalah",
dinilai orang.

## BITS-8 Tanpa ungkapan, peribahasa dan kiasan

**Aturan.** Tulis artinya langsung dengan kata biasa. Ini juga berlaku
untuk ungkapan Inggris yang sering dicampur di kantor.

**Perlu diperbaiki.** "Proyek ini sudah di ujung tanduk, jadi jangan cari
kambing hitam."

**Sudah pas.** "Proyek ini terlambat tiga minggu. Fokus kita sekarang
memperbaiki jadwal."

**Alasan.** Ungkapan butuh pengetahuan budaya untuk dipahami. Pembaca dari
daerah lain, rekan asing, atau tool penerjemah bisa salah tangkap.

**Dicek.** Sebagian. Mesin menandai ungkapan dari daftar tertutup ini.

- Peribahasa: `air susu dibalas air tuba`, `bagai air di daun talas`,
  `besar pasak daripada tiang`, `gali lubang tutup lubang`,
  `lempar batu sembunyi tangan`, `nasi sudah menjadi bubur`,
  `sambil menyelam minum air`, `setali tiga uang`,
  `tong kosong nyaring bunyinya`.
- Kiasan: `angin segar`, `benang merah`, `bola panas`, `buah simalakama`,
  `cuci tangan`, `di ujung tanduk`, `jalan di tempat`, `jam karet`,
  `kambing hitam`, `kejar tayang`, `lampu hijau`, `makan gaji buta`,
  `naik daun`, `panjang tangan`, `pukul rata`, `titik terang`.
- Ungkapan Inggris: `at the end of the day`, `game changer`,
  `low-hanging fruit`, `on the same page`, `out of the box`,
  `silver bullet`, `think outside the box`, `touch base`.

Ungkapan lain dinilai orang.

## BITS-9 Tanpa kata pengisi

**Aturan.** Buang kata yang tidak menambah arti, dan kata yang dobel
maknanya.

**Perlu diperbaiki.** "Adapun dalam rangka persiapan UAT, perlu diketahui
bahwa data uji adalah merupakan tanggung jawab tim development."

**Sudah pas.** "Untuk persiapan UAT, tim development menyiapkan data uji."

**Alasan.** Kata pengisi membuat kalimat lebih panjang tanpa info baru, dan
membuat teks terdengar seperti surat dinas.

**Dicek.** Sebagian. Mesin menandai kata dari daftar ini, dengan
penggantinya:

| Kata pengisi | Ganti dengan |
|---|---|
| `adalah merupakan` | adalah |
| `adapun` | (buang) |
| `agar supaya` | agar |
| `bahwasanya` | bahwa |
| `berkenaan dengan hal tersebut` | karena itu |
| `dalam rangka` | untuk |
| `demi untuk` | untuk |
| `pada dasarnya` | (buang) |
| `perlu diketahui bahwa` | (buang) |
| `perlu kami sampaikan bahwa` | (buang) |
| `sebagaimana mestinya` | dengan benar |
| `sehubungan dengan hal tersebut` | karena itu |
| `seperti yang kita ketahui` | (buang) |
| `yang mana` | yang |

## BITS-10 Maksimal dua "yang" dalam satu kalimat

**Aturan.** Satu kalimat paling banyak punya dua kata "yang". Kalau lebih,
pecah kalimatnya.

**Perlu diperbaiki.** "Data yang dikirim service yang baru ke database yang
lama ditolak."

**Sudah pas.** "Service baru mengirim data ke database lama. Database lama
menolak data itu."

**Alasan.** Setiap "yang" membuka anak kalimat baru. Tiga anak kalimat
bertumpuk membuat pembaca kehilangan subjeknya.

**Dicek.** Mesin menghitung kata "yang" di setiap kalimat.

## BITS-11 Rangkaian kata benda maksimal empat kata

**Aturan.** Jangan susun lebih dari empat kata benda berturut-turut.
Sambungkan dengan "untuk", "dari" atau "milik", atau pecah kalimatnya.

**Perlu diperbaiki.** "Modul sistem informasi manajemen data nasabah sudah
live."

**Sudah pas.** "Modul untuk mengelola data nasabah sudah live."

**Alasan.** Rangkaian kata benda yang panjang bisa dibaca dengan beberapa
cara. Pembaca harus menebak kata mana menjelaskan kata mana.

**Dicek.** Sebagian. Mesin menghitung kata yang kemungkinan kata benda.
Kata seperti itu bukan kata tugas atau bilangan, dan tidak punya imbuhan
kata kerja (me-, ber-, di-, ter-, -kan). Kata itu juga tidak pakai huruf
besar, kecuali kata pertama kalimat. Di kalimat perintah, kata pertama
tidak ikut dihitung, karena itu kata kerjanya. Nama dan singkatan
seperti "Kantor Cabang Utama" atau "API" memutus rangkaian. Tanda baca
juga memutus rangkaian. Aturan ini petunjuk, bukan analisis tata bahasa:
mesin bisa melewatkan sebagian rangkaian.

## BITS-12 Daftar atau tabel untuk langkah dan pilihan

**Aturan.** Tulis langkah sebagai daftar bernomor. Tulis pilihan dan
perbandingan sebagai daftar atau tabel. Untuk setiap pilihan, tulis
namanya, efeknya dan biayanya.

**Perlu diperbaiki.** "Kita bisa pakai cache yang lebih cepat tapi butuh
memory lebih, atau query langsung yang lebih lambat tapi datanya selalu
baru."

**Sudah pas.**

| Pilihan | Efek | Biaya |
|---|---|---|
| Cache | Response lebih cepat | Memory lebih besar; data bisa telat 5 menit |
| Query langsung | Data selalu baru | Response lebih lambat |

**Alasan.** Tabel membuat perbedaannya terlihat dalam satu pandangan.

**Dicek.** Orang.

## BITS-13 Nama teknis ditulis persis

**Aturan.** Tulis nama command, file, field, tabel dan error persis seperti
di kode atau tool. Taruh di dalam backtick kalau formatnya mendukung.

**Perlu diperbaiki.** "Jalankan perintah test di folder api."

**Sudah pas.** "Jalankan `make test` di folder `api`."

**Alasan.** Pembaca bisa copy namanya langsung dan mencarinya di kode.

**Dicek.** Orang.

## BITS-14 Imbuhan untuk kata Inggris pakai tanda hubung

**Aturan.** Kalau imbuhan Indonesia dipasang ke kata Inggris, pakai tanda
hubung: di-review, ter-cover, di-deploy, men-deploy, file-nya.

**Perlu diperbaiki.** "Semua test case sudah direview dan requirementnya
tercover."

**Sudah pas.** "Semua test case sudah di-review dan requirement-nya
ter-cover."

**Alasan.** Tanda hubung menjaga kata Inggrisnya tetap terbaca utuh, dan
istilahnya tetap bisa dicari di dokumen.

**Dicek.** Orang. Mesin tidak bisa membedakan kata Inggris dari kata
Indonesia tanpa kamus.

## BITS-15 Satu kata sapaan

**Aturan.** Pilih satu kata sapaan untuk pembaca, misalnya "Anda", dan pakai
terus dalam satu dokumen. Untuk instruksi, kalimat perintah tanpa sapaan
biasanya paling pas.

**Perlu diperbaiki.** "Anda membuka menu Settings. Lalu kamu pilih tab
Security. Bapak/Ibu menyimpan perubahan."

**Sudah pas.** "Buka menu Settings. Pilih tab Security. Simpan perubahan."

**Alasan.** Sapaan yang berganti-ganti membuat nada dokumen tidak
konsisten, dan pembaca bertanya apakah instruksinya untuk orang yang
berbeda.

**Dicek.** Orang.

## Yang dicek mesin dan yang dinilai orang

Dicek mesin (check `bits`, setiap temuan adalah peringatan, tidak pernah
error):

- BITS-1 panjang kalimat;
- BITS-4 pasif dengan "oleh";
- BITS-7 istilah kaku dari daftar;
- BITS-8 ungkapan dari daftar;
- BITS-9 kata pengisi dari daftar;
- BITS-10 jumlah "yang";
- BITS-11 rangkaian kata benda.

Dinilai orang:

- BITS-2 satu ide per kalimat;
- BITS-3 kalimat perintah untuk instruksi;
- BITS-4 pasif tanpa "oleh";
- BITS-5 nada: situasi, bukan salah siapa;
- BITS-6 satu istilah untuk satu hal;
- BITS-7 istilah kaku yang juga punya arti biasa;
- BITS-8 ungkapan di luar daftar;
- BITS-12 daftar dan tabel;
- BITS-13 nama teknis;
- BITS-14 tanda hubung untuk imbuhan;
- BITS-15 satu kata sapaan.

Sebelum menyerahkan teks, baca setiap kalimat dengan suara keras. Setiap
kalimat harus terdengar seperti diucapkan rekan satu tim di rapat.

## Cara mesin membaca teks

- Kalimat berakhir di titik, tanda tanya atau tanda seru, juga sebelum
  kurung tutup atau tanda kutip tutup. Singkatan seperti "dll.", "dsb.",
  "dst.", "mis." dan "yth." tidak mengakhiri kalimat. Titik di nomor versi
  (1.8.4) juga tidak.
- Judul adalah satu kalimat. Butir daftar memulai kalimat baru.
- Blok kode dan baris tabel dilewati. Kode di dalam backtick dihitung satu
  kata.
- Teks di dalam tanda kutip dua, lurus atau melengkung, adalah sebutan,
  bukan pemakaian. Aturan pasif, ungkapan, kata pengisi, istilah kaku,
  "yang" dan kata benda tidak membacanya. Katanya tetap dihitung untuk
  panjang kalimat.
- Huruf besar dan kecil dianggap sama saat mencocokkan daftar.
