#!/bin/bash
# Nama  : Alief Athallah Putra
# NIM   : 2407421016
# Kelas : TMJ 4A
# Matkul: Pemrograman Perangkat Keras
# Dosen : Ariawan Andi Suhandana, S.Kom., M.T.I.
# NIP   : 198501292010121003

read -rp "Masukkan nama/path file: " file

if [ -e "$file" ] && [ -r "$file" ] && [ -s "$file" ]; then
  echo "File ada, dapat dibaca, dan tidak kosong."
else
  [ ! -e "$file" ] && echo "- File tidak ada."
  [ -e "$file" ] && [ ! -r "$file" ] && echo "- File ada, tetapi tidak dapat dibaca."
  [ -e "$file" ] && [ -r "$file" ] && [ ! -s "$file" ] && echo "- File ada dan dapat dibaca, tetapi kosong."
fi
