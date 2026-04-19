#!/bin/bash
# Nama  : Alief Athallah Putra
# NIM   : 2407421016
# Kelas : TMJ 4A
# Matkul: Pemrograman Perangkat Keras
# Dosen : Ariawan Andi Suhandana, S.Kom., M.T.I.
# NIP   : 198501292010121003

# Positional Parameter
LOG_FILE="$1"
KEYWORD="$2"

# User Defined Variable
REPORT_DIR="$HOME/laporan_audit"
TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
REPORT_FILE="$REPORT_DIR/laporan_audit_${TIMESTAMP}.txt"

mkdir -p "$REPORT_DIR"

if [ -z "$LOG_FILE" ] || [ -z "$KEYWORD" ]; then
  echo "Penggunaan: $0 <file_log> <kata_kunci>"
  exit 1
fi

if [ ! -f "$LOG_FILE" ]; then
  echo "Error: file log '$LOG_FILE' tidak ditemukan."
  exit 1
fi

if [ ! -r "$LOG_FILE" ]; then
  echo "Error: file log '$LOG_FILE' tidak dapat dibaca."
  exit 1
fi

echo "=== AUDIT LOG ==="
printf "User           : %s\n" "$USER"
printf "Home Directory : %s\n" "$HOME"
printf "File Log       : %s\n" "$LOG_FILE"
printf "Kata Kunci     : %s\n" "$KEYWORD"
printf "Laporan        : %s\n" "$REPORT_FILE"
printf "Waktu Analisis : %s\n\n" "$(date '+%F %T')"

{
  echo "=== HEADER LAPORAN AUDIT ==="
  printf "User           : %s\n" "$USER"
  printf "Home Directory : %s\n" "$HOME"
  printf "File Log       : %s\n" "$LOG_FILE"
  printf "Kata Kunci     : %s\n" "$KEYWORD"
  printf "Waktu Analisis : %s\n\n" "$(date '+%F %T')"

  echo "=== JUMLAH TOTAL BARIS ==="
  wc -l "$LOG_FILE"
  echo

  echo "=== 10 BARIS PERTAMA ==="
  head -n 10 "$LOG_FILE"
  echo

  echo "=== 10 BARIS TERAKHIR ==="
  tail -n 10 "$LOG_FILE"
  echo

  echo "=== HASIL PENCARIAN KATA KUNCI ==="
  grep -in -- "$KEYWORD" "$LOG_FILE"
  echo

  echo "=== JUMLAH KEMUNCULAN KATA KUNCI ==="
  grep -ic -- "$KEYWORD" "$LOG_FILE"
  echo

  echo "=== BARIS ERROR (REGEX) ==="
  grep -En 'ERROR|Error|error' "$LOG_FILE"
  echo

  echo "=== DETEKSI IP ADDRESS (REGEX) ==="
  grep -Eo '([0-9]{1,3}\.){3}[0-9]{1,3}' "$LOG_FILE" | sort | uniq -c | sort -nr
  echo

  echo "=== 5 POLA TERATAS BERDASARKAN FIELD PERTAMA ==="
  awk '{print $1}' "$LOG_FILE" | sort | uniq -c | sort -nr | head -n 5
  echo
} > "$REPORT_FILE"

echo "Analisis selesai. Laporan tersimpan di: $REPORT_FILE"
echo "Contoh Job Control manual: grep -in -- '$KEYWORD' '$LOG_FILE' > /dev/null &"
echo "Lalu cek dengan: jobs    dan kembalikan ke foreground dengan: fg"
echo "Contoh History manual: ketik history atau jalankan !<nomor_perintah>"
