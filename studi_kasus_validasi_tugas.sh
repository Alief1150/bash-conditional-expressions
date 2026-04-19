#!/bin/bash
# Nama  : Alief Athallah Putra
# NIM   : 2407421016
# Kelas : TMJ 4A
# Matkul: Pemrograman Perangkat Keras
# Dosen : Ariawan Andi Suhandana, S.Kom., M.T.I.
# NIP   : 198501292010121003

read -rp "Masukkan nama/path folder pengumpulan: " folder
file_tugas="$folder/tugas.sh"

if [ -z "$folder" ]; then
  echo "Error: nama folder tidak boleh kosong."
  exit 1
fi

if [ ! -d "$folder" ]; then
  echo "Error: folder '$folder' tidak ditemukan atau bukan direktori."
  exit 1
fi

if [ ! -e "$file_tugas" ]; then
  echo "Error: file tugas.sh tidak ada di dalam folder '$folder'."
  exit 1
fi

if [ ! -f "$file_tugas" ]; then
  echo "Error: '$file_tugas' ada, tetapi bukan file biasa."
  exit 1
fi

if [ ! -x "$file_tugas" ]; then
  echo "Error: file '$file_tugas' tidak memiliki izin eksekusi."
  exit 1
fi

echo "Status: siap dinilai."
