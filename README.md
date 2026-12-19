# Program Simulasi Pengelolaan Antrean IGD

Tugas Proyek Mata Kuliah **Berpikir Komputasional dan Pengenalan Pemrograman (BKPP / CII-1A3)**  
Program Studi S1 Teknologi Informasi — Universitas Telkom (TA 2026/2027 Semester Ganjil)

## Anggota Kelompok
1. **Angkasa Raditya Hario** — NIM: `110022600153`
2. **Dzaky Rendra Baruna Barlianto** — NIM: `110022630015`

## Deskripsi Program
Program berbasis CLI menggunakan **Bahasa Go (Golang)** yang **hanya menggunakan `import "fmt"`** (sesuai aturan ketat mata kuliah, tanpa library tambahan, tanpa `:=`, dan tanpa `break`/`continue`) untuk menyimulasikan alur antrean dan triase pasien IGD dalam satu shift jaga dokter.

### Fitur & Kesesuaian Materi (Pekan 1 – Pekan 14)
- **Tipe Data & Operasi Dasar (Pekan 1–2):** Menggunakan keempat tipe data dasar (`int`, `float64`, `string`, `bool`) serta operasi pembagian bulat (`/` / `div`) dan sisa bagi (`%` / `mod`) untuk mengonversi menit ke format `jam` dan `menit`.
- **Perulangan Lengkap (Pekan 5–6):**
  - *Repeat-Until* (`for valid = false; !valid;`) untuk validasi setiap input agar aman dari salah ketik huruf maupun angka `<= 0`.
  - *While-Loop* (`for lanjut == "y" || lanjut == "Y"`) untuk memproses antrean pasien selama shift berlangsung.
  - *For-Loop* (`for i = 1; i <= jumlah; i++`) untuk mencetak grafik batang (`*`) ringkasan pasien per kategori.
- **Boolean & Percabangan (Pekan 9–11, 14):** Cek ketersediaan ruang biasa/isolasi, pencegahan sisa jam jaga minus (`durasi > sisaWaktu`), klasifikasi warna triase (`Merah`, `Kuning`, `Hijau`), serta pencegahan pembagian dengan nol (`if tertangani > 0`).

## Cara Menjalankan
```bash
go run main.go
```
> **Catatan:** Masukkan nama pasien dalam **satu kata** (tanpa spasi) karena program hanya menggunakan `fmt.Scan` sesuai aturan tugas.

## Flowchart
![Flowchart Program Simulasi Pengelolaan Antrean IGD](flowchart_igd.png)

## Daftar File Repository
- `main.go` — Kode program utama (Golang, hanya `import "fmt"`).
- `PSEUDOCODE.md` — Pseudocode lengkap standar notasi Universitas Telkom.
- `flowchart_igd.png` — Satu diagram alir utuh yang sinkron 1-to-1 dengan `main.go`.
- `go.mod` — Identitas modul Go.
