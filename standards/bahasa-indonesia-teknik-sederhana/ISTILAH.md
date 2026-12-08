# Daftar istilah BITS

Daftar ini memuat istilah teknis yang sering muncul, dengan bentuk yang
dipakai dalam BITS (aturan BITS-7). Patokannya adalah cara engineer di
Indonesia bicara saat rapat, bukan kamus baku. Istilah Inggris yang sudah
umum tetap dipakai. Kata Indonesia dipakai kalau memang itu yang biasa
diucapkan.

Kolom:

- **Istilah**: istilah asal, biasanya bahasa Inggris.
- **Pakai**: bentuk yang ditulis.
- **Hindari**: terjemahan yang terdengar kaku. Yang dicetak tebal ditandai
  oleh check `bits` (lihat `aturan.json`, `istilahKaku`); yang lain dinilai
  orang, karena kata itu juga punya arti biasa.
- **Catatan**: contoh pemakaian atau imbuhan.

Kata kerja Inggris diberi imbuhan dengan tanda hubung (BITS-14):
di-deploy, men-deploy, di-review, ter-cover, di-merge, file-nya.

## Proses dan rilis

| Istilah | Pakai | Hindari | Catatan |
|---|---|---|---|
| deploy | deploy | **penggelaran** | "Deploy ke staging jam 14.00." |
| release | release, rilis | | Keduanya umum: "release v2.1", "rilis minggu depan". |
| rollback | rollback | | "Rollback ke versi 2.0." |
| hotfix | hotfix | | |
| requirement | requirement | persyaratan | "Persyaratan" dipakai untuk syarat administrasi, bukan requirement sistem. |
| review | review | tinjauan | "Requirement ini sudah di-review." |
| approval | approval, persetujuan | | "Menunggu approval dari owner." |
| UAT | UAT | uji penerimaan pengguna | "UAT dijadwalkan dua minggu." |
| test case | test case | kasus uji | |
| scope | scope, cakupan | | "Fitur ini di luar scope sprint ini." |
| cover (requirement) | ter-cover | tertutup, tercakup | "Semua requirement sudah ter-cover." "Tertutup" punya arti lain ("rapat tertutup"). |
| alternative not chosen | opsi yang tidak dipilih | kalah | "Opsi B tidak dipilih karena biayanya lebih besar." |
| timeline | timeline, jadwal | lini masa | |
| deadline | deadline, tenggat | | |
| progress | progress | kemajuan | "Progress-nya sudah 70%." |
| feedback | feedback, masukan | umpan balik | |
| follow up | follow up, tindak lanjut | | Keduanya umum. |
| margin | margin | | |
| stakeholder | stakeholder | pemangku kepentingan | Di dokumen resmi pemerintah, "pemangku kepentingan" tetap dipakai. |

## Kode dan repository

| Istilah | Pakai | Hindari | Catatan |
|---|---|---|---|
| bug | bug | kutu | |
| issue | issue | | |
| commit | commit | | "Sudah di-commit." |
| branch | branch | cabang | "Cabang" dipakai untuk kantor cabang. |
| merge | merge | penggabungan | "Branch ini sudah di-merge." |
| framework | framework | kerangka kerja | "Kerangka kerja" tetap dipakai untuk regulasi. |
| library | library | pustaka | |
| middleware | middleware | **perangkat tengah** | |
| endpoint | endpoint | titik akhir | |
| API | API | | |
| log | log | catatan | "Cek log-nya dulu." |
| timeout | timeout | | |
| setting | setting, pengaturan | | Keduanya umum. |
| update | update | pemutakhiran | "Pemutakhiran data" umum di dokumen resmi; di tim, "update". |
| install | install | pasang | "Install agent-nya di server." |

## Infrastruktur

| Istilah | Pakai | Hindari | Catatan |
|---|---|---|---|
| server | server | **peladen** | |
| database | database | **pangkalan data**, basis data | "Basis data" umum di dokumen akademik; di tim, "database". |
| backup | backup | cadangan | "Backup-nya jalan tiap malam." |
| restore | restore | pemulihan | |
| monitoring | monitoring | pemantauan | |
| maintenance | maintenance | pemeliharaan | "Jadwal maintenance hari Sabtu." |
| storage | storage | penyimpanan | |
| cache | cache | | |
| online | online | **daring** | |
| offline | offline | **luring** | |

## Aplikasi dan pengguna

| Istilah | Pakai | Hindari | Catatan |
|---|---|---|---|
| user | user, pengguna | | Keduanya umum; pilih satu per dokumen (BITS-6). |
| login | login | masuk log | |
| password | password, kata sandi | | Keduanya umum. |
| browser | browser | **peramban** | |
| cookie | cookie | **kuki** | |
| link | link | **pranala**, tautan | "Tautan" juga umum di dokumen resmi. |
| email | email | **surel** | |
| device | device, HP | **gawai** | "HP" untuk telepon genggam. |
| mouse | mouse | **tetikus** | |
| slide | slide | **salindia** | |
| file | file | berkas | "Berkas" umum di dokumen administrasi. |
| folder | folder | map | |
| download | download, unduh | | Keduanya umum. |
| upload | upload, unggah | | Keduanya umum. |
| dashboard | dashboard | dasbor | |
| report | laporan | | "Laporan" yang biasa diucapkan. |
| meeting | rapat, meeting | | Keduanya umum. |
| invoice | invoice, tagihan | | |
| screenshot | screenshot | tangkapan layar | |

## Menambah istilah

Tambah istilah lewat perubahan pada file ini. Kalau bentuk kakunya tidak
punya arti lain, tambahkan juga ke `istilahKaku` di `aturan.json`, lalu
jalankan test-nya. Test memastikan setiap istilah di `istilahKaku` punya
baris di sini dengan bentuk yang sama.
