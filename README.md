# Simulator Antrean dan Triase Pasien IGD

Tugas Proyek Mata Kuliah **Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)**  
Program Studi S1 Teknologi Informasi — TA 2026/2027 Semester Ganjil

## Anggota Kelompok
1. **Angkasa Raditya Hario** — NIM: `110022600153`
2. **Dzaky Rendra Baruna Barlianto** — NIM: `110022630015`

## Deskripsi Program
Program berbasis CLI menggunakan **Bahasa Go (Golang)** (hanya menggunakan `import "fmt"`) untuk menyimulasikan alur antrean dan triase pasien IGD dalam satu shift jaga dokter.

### Fitur Utama
- **Pengaturan Awal Shift**: Input kapasitas ruang IGD biasa, kapasitas ruang isolasi, dan batas waktu jam jaga dokter (menit).
- **Triase Pasien**: Klasifikasi kode warna `Merah` (Prioritas 1), `Kuning` (Prioritas 2), dan `Hijau` (Prioritas 3), serta kebutuhan ruang isolasi (`true`/`false`).
- **Validasi Input & Error Handling**: Menangani input salah tipe (misal huruf di kolom angka/boolean), nilai `<= 0`, kode triase tidak dikenal, dan pilihan `y/n` tidak valid tanpa crash atau *infinite loop*.
- **Anti Minus & Anti Selisih Hitung**: Pasien yang durasinya melebihi sisa waktu jam jaga atau ruangnya penuh otomatis dicatat sebagai **pasien tertunda** tanpa mengurangi sisa waktu maupun kapasitas ruang.
- **Rekap Akhir Shift**: Rincian pasien tertangani per triase, pemakaian isolasi, rincian alasan pasien tertunda, sisa kapasitas/waktu + persentase utilisasi, rata-rata waktu tunggu (`float64`, aman dari pembagian nol), rata-rata durasi tindakan, dan pasien dengan tindakan terlama.

## Cara Menjalankan
Pastikan Go sudah terpasang, lalu jalankan perintah berikut di terminal:

```bash
go run main.go
```

> **Catatan:** Masukkan nama pasien dalam **satu kata** (tanpa spasi) karena program hanya menggunakan `fmt.Scan` sesuai aturan tugas.
