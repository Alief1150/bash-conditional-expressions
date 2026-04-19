#!/bin/bash
# Nama  : Alief Athallah Putra
# NIM   : 2407421016
# Kelas : TMJ 4A
# Matkul: Pemrograman Perangkat Keras
# Dosen : Ariawan Andi Suhandana, S.Kom., M.T.I.
# NIP   : 198501292010121003
# Catatan: deck tidak memuat rubrik PNJ rinci, jadi script ini memakai skema nilai umum A-E.

read -rp "Masukkan nilai akhir mahasiswa (0-100): " nilai

if ! [[ "$nilai" =~ ^[0-9]+$ ]]; then
  echo "Error: nilai harus berupa angka bulat 0-100."
  exit 1
fi

if [ "$nilai" -lt 0 ] || [ "$nilai" -gt 100 ]; then
  echo "Error: nilai harus berada pada rentang 0-100."
  exit 1
fi

if [ "$nilai" -ge 85 ]; then
  grade="A"
  status="Lulus"
elif [ "$nilai" -ge 75 ]; then
  grade="B"
  status="Lulus"
elif [ "$nilai" -ge 65 ]; then
  grade="C"
  status="Lulus"
elif [ "$nilai" -ge 50 ]; then
  grade="D"
  status="Lulus Bersyarat"
else
  grade="E"
  status="Tidak Lulus"
fi

echo "Nilai akhir : $nilai"
echo "Grade       : $grade"
echo "Status      : $status"
