# Program Simulasi Pengelolaan Antrean IGD

Tugas Proyek Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman (BKPP / CII-1A3)  
S1 Teknologi Informasi, Universitas Telkom (TA 2026/2027 Semester Ganjil)

## Anggota Kelompok
1. Angkasa Raditya Hario (110022600153)
2. Dzaky Rendra Baruna Barlianto (110022630015)

## Deskripsi
Program ini dibuat dengan bahasa Go untuk menyimulasikan antrean dan triase pasien IGD selama satu shift dokter. Sesuai aturan tugas, program hanya memakai `import "fmt"` tanpa library tambahan.

Fitur yang ada di program:
- Pengaturan awal shift (kapasitas ruang biasa, kapasitas ruang isolasi, dan batas jam jaga dokter dalam menit).
- Input data pasien (nama satu kata, warna triase Merah/Kuning/Hijau, durasi tindakan, dan kebutuhan ruang isolasi).
- Validasi input supaya program tidak error kalau ada salah ketik huruf atau angka kurang dari atau sama dengan 0.
- Pengecekan kapasitas ruang dan sisa jam jaga dokter agar pasien yang tidak muat dicatat sebagai tertunda dan sisa waktu tidak minus.
- Konversi menit ke format jam dan menit menggunakan pembagian bulat (`/`) dan sisa bagi (`%`).
- Rekap akhir shift berupa jumlah pasien tertangani per triase, pasien tertunda, sisa ruang, waktu terpakai, rata-rata waktu tunggu, dan grafik batang sederhana dengan tanda `*`.

## Cara Menjalankan
```bash
go run main.go
```
Catatan: nama pasien diisi satu kata tanpa spasi karena input memakai `fmt.Scan`.

## Flowchart
![Flowchart Program Simulasi Pengelolaan Antrean IGD](flowchart_igd.png)

## Isi Repository
- `main.go`: kode program Go
- `PSEUDOCODE.md`: pseudocode program
- `flowchart_igd.png`: gambar flowchart
- `go.mod`: file modul Go
