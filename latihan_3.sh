#!/bin/bash
# Nama  : Alief Athallah Putra
# NIM   : 2407421016
# Kelas : TMJ 4A
# Matkul: Pemrograman Perangkat Keras
# Dosen : Ariawan Andi Suhandana, S.Kom., M.T.I.
# NIP   : 198501292010121003

read -rp "Masukkan nama mahasiswa: " nama

if [ -z "$nama" ]; then
  echo "Error: nama mahasiswa tidak boleh kosong."
  exit 1
fi

echo "Halo, $nama!"
printf "Selamat datang, %s. Semoga praktikum berjalan lancar.\n" "$nama"
