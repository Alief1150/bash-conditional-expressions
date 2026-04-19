#!/bin/bash
# Nama  : Alief Athallah Putra
# NIM   : 2407421016
# Kelas : TMJ 4A
# Matkul: Pemrograman Perangkat Keras
# Dosen : Ariawan Andi Suhandana, S.Kom., M.T.I.
# NIP   : 198501292010121003

read -rp "Masukkan sebuah angka: " angka

if ! [[ "$angka" =~ ^-?[0-9]+$ ]]; then
  echo "Error: input harus berupa bilangan bulat."
  exit 1
fi

if [ "$angka" -gt 0 ]; then
  echo "Angka $angka adalah bilangan positif."
elif [ "$angka" -lt 0 ]; then
  echo "Angka $angka adalah bilangan negatif."
else
  echo "Angka yang dimasukkan adalah nol."
fi
