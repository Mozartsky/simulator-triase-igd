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

## Flowchart dan Penjelasannya

### Bagian 1 — Pengaturan Awal Shift & Input Validasi Pasien
![Flowchart Bagian 1](flowchart_bagian1.png)

### Bagian 2 — Keputusan Triase, Rekap Akhir & Grafik For-Loop
![Flowchart Bagian 2](flowchart_bagian2.png)

### Penjelasan Alur Flowchart
Program dimulai dari simbol Terminator **Mulai**, dilanjutkan dengan tahap inisialisasi nilai `0` untuk seluruh variabel akumulator (`waktuBerjalan`, `totalTunggu`, `merah`, `kuning`, `hijau`, `pakaiIsolasi`, dan `tertunda`). Selanjutnya, program masuk ke tahap pengaturan awal shift yang menggunakan tiga perulangan kondisi akhir (*Repeat-Until*) terpisah untuk memastikan masukan kapasitas ruang biasa (`sisaBiasa`), kapasitas ruang isolasi (`sisaIsolasi`), dan batas jam jaga dokter (`batasWaktu`) berupa bilangan bulat lebih dari `0`, lalu menyalin `batasWaktu` ke `sisaWaktu`.

Program kemudian memasuki perulangan utama berbasis kondisi awal (*While-Loop*) selama `lanjut` bernilai `"y"` atau `"Y"`. Di dalam setiap iterasi pasien, petugas memasukkan nama serta melewati tiga perulangan validasi (*Repeat-Until*) terpisah untuk memastikan triase, durasi, dan kebutuhan ruang isolasi valid, lalu berlanjut melalui penghubung **A** ke Bagian 2. Berikutnya, percabangan mengecek ketersediaan ruang (`ruangAda`) berdasarkan `isolasi` dan kecukupan sisa jam jaga (`durasi <= sisaWaktu`). Jika ruang penuh atau sisa jam jaga tidak mencukupi, pasien dicatat sebagai tertunda tanpa mengurangi stok ruang maupun waktu. Sebaliknya, jika kedua syarat terpenuhi, pasien dinyatakan tertangani, waktu tunggu dikonversi ke format jam dan menit (`div 60` dan `mod 60`) serta diakumulasi, durasi ditambahkan ke `waktuBerjalan`, stok ruang (`sisaIsolasi` atau `sisaBiasa`) serta sisa waktu dikurangi, dan penghitung kategori triase (`merah`, `kuning`, atau `hijau`) bertambah. Setelah menampilkan sisa kapasitas beserta konversi sisa jam jaga, petugas diminta konfirmasi ulang (`y/n`) lalu kembali ke *While-Loop* melalui penghubung **B**. Ketika perulangan utama berhenti (jalur *Tidak* melalui penghubung **C**), program menghitung total pasien tertangani, persentase dan konversi jam-menit waktu terpakai, serta rata-rata waktu tunggu (dengan pengaman pembagian nol `if tertangani > 0`), lalu mencetak rekap akhir beserta grafik batang menggunakan empat perulangan pencacah (*For-Loop*) sekuensial hingga mencapai simbol **Selesai**.

## Daftar File Repository
- `main.go` — Kode program utama (Golang, hanya `import "fmt"`).
- `PSEUDOCODE.md` — Pseudocode lengkap standar notasi Universitas Telkom.
- `PENJELASAN_FLOWCHART.md` — Penjelasan tertulis flowchart untuk laporan.
- `flowchart_bagian1.png` & `flowchart_bagian2.png` — Diagram alir lengkap 1-to-1 dengan kode.
- `go.mod` — Identitas modul Go.
