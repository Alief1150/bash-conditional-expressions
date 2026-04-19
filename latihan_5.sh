#!/bin/bash
# Nama  : Alief Athallah Putra
# NIM   : 2407421016
# Kelas : TMJ 4A
# Matkul: Pemrograman Perangkat Keras
# Dosen : Ariawan Andi Suhandana, S.Kom., M.T.I.
# NIP   : 198501292010121003

read -rp "Masukkan pilihan (start/stop/status): " pilihan

case "$pilihan" in
  start)
    echo "Layanan berhasil dijalankan."
    ;;
  stop)
    echo "Layanan berhasil dihentikan."
    ;;
  status)
    echo "Status layanan: aktif dan siap digunakan."
    ;;
  *)
    echo "Pilihan tidak valid. Gunakan: start, stop, atau status."
    exit 1
    ;;
esac
