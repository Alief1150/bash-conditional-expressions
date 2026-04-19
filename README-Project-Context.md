# Penjelasan Konteks Soal

## Identitas

* Nama: Alief Athallah Putra
* NIM: 2407421016
* Kelas: TMJ 4A
* Mata Kuliah: Pemrograman Perangkat Jaringan

---

# 1. Konteks Latihan 1–5

Latihan 1–5 dirancang untuk membangun pemahaman dasar mengenai **ekspresi dan test dalam Bash shell**. Fokus utama dari bagian ini adalah penggunaan operator numerik, string, file, serta percabangan.

## Tujuan Umum

* Memahami cara kerja input dari user
* Menggunakan ekspresi kondisi dalam shell
* Menerapkan percabangan (`if`, `elif`, `else`, `case`)
* Melakukan validasi data sederhana

## Latihan 1

**Konteks:**
Mengklasifikasikan sebuah angka sebagai positif, negatif, atau nol.

**Tujuan:**

* Melatih penggunaan operator numerik (`-gt`, `-lt`, `-eq`)
* Melatih struktur percabangan `if`

---

## Latihan 2

**Konteks:**
Melakukan pengecekan terhadap file yang dimasukkan oleh user.

**Tujuan:**

* Menggunakan file test operator (`-e`, `-r`, `-s`)
* Mencegah error saat file tidak valid
* Membangun dasar validasi file pada sistem Linux

---

## Latihan 3

**Konteks:**
Validasi input nama mahasiswa.

**Tujuan:**

* Menggunakan string test (`-z`, `-n`)
* Menangani input kosong
* Menggunakan `echo` dan `printf`

---

## Latihan 4

**Konteks:**
Sistem penilaian mahasiswa berdasarkan nilai.

**Tujuan:**

* Menggunakan operator numerik
* Menerapkan `if-elif-else`
* Mengklasifikasikan nilai ke dalam grade

---

## Latihan 5

**Konteks:**
Membuat menu sederhana berbasis perintah.

**Tujuan:**

* Menggunakan `case`
* Mengelola input berbasis pilihan
* Simulasi kontrol sistem sederhana

---

# 2. Konteks Soal Studi Kasus

## Skenario

Validasi pengumpulan tugas praktikum oleh dosen.

## Permasalahan

Dosen membutuhkan script untuk memastikan bahwa:

* Folder tugas ada
* File `tugas.sh` tersedia
* File tersebut executable

## Tujuan

* Menghindari kesalahan saat penilaian
* Memastikan standar pengumpulan tugas

## Konsep yang Digunakan

* File test operator (`-d`, `-f`, `-x`)
* Operator logika (`&&`)
* Percabangan `if`

## Output yang Diharapkan

* Status "siap dinilai" jika valid
* Pesan error jika tidak memenuhi syarat

---

# 3. Konteks Soal Gabungan Komprehensif

## Skenario

Membangun script analisis log sistem bernama `audit_log.sh`.

## Tujuan Utama

Menggabungkan seluruh konsep shell scripting dalam satu implementasi nyata.

## Fitur yang Harus Ada

* Positional parameter (input file log dan keyword)
* User-defined variable
* Environment variable (contoh: `$HOME`, `$USER`)
* Output menggunakan `echo` dan `printf`

## Pengolahan Data

* Redirection (`>`)
* Pipeline (`|`)
* Filter (`grep`, `sort`, `uniq`, `wc`, dll)
* Regex untuk pencarian pola (IP, ERROR, tanggal)

## Manajemen Proses

* Job control (`&`, `jobs`, `fg`)
* History command

## Output

* File laporan hasil analisis
* Informasi ringkasan di terminal

---

# Kesimpulan

Ketiga bagian soal ini membentuk alur pembelajaran bertahap:

1. **Latihan 1–5** → dasar logika dan validasi
2. **Studi Kasus** → implementasi dunia nyata
3. **Komprehensif** → integrasi semua konsep

Dengan menyelesaikan seluruh bagian ini, mahasiswa diharapkan mampu:

* Menulis shell script yang valid
* Mengelola input dan output
* Membangun automasi sederhana berbasis Linux

