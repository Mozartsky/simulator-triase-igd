package main

import "fmt"

// =========================================================================
// Program Simulasi Pengelolaan Antrean IGD (BKPP - S1 Teknologi Informasi)
// Kelompok:
//   1. Angkasa Raditya Hario         (NIM: 110022600153)
//   2. Dzaky Rendra Baruna Barlianto (NIM: 110022630015)
// =========================================================================

func main() {
	var sisaBiasa, sisaIsolasi, batasWaktu, sisaWaktu, durasi, i int
	var waktuBerjalan, totalTunggu, merah, kuning, hijau, pakaiIsolasi, tertunda, tertangani int
	var jamTunggu, menitTunggu, jamSisa, menitSisa, jamTerpakai, menitTerpakai int
	var nama, triase, inputIsolasi, lanjut, sampah string
	var isolasi, ruangAda, valid bool
	var rataTunggu, persenWaktu float64
	var err error

	waktuBerjalan = 0
	totalTunggu = 0
	merah = 0
	kuning = 0
	hijau = 0
	pakaiIsolasi = 0
	tertunda = 0

	fmt.Println("================================================")
	fmt.Println("    PROGRAM SIMULASI PENGELOLAAN ANTREAN IGD    ")
	fmt.Println("================================================")

	// BLOK 1: Pengaturan Awal Shift (Repeat-Until tanpa break)
	for valid = false; !valid; {
		fmt.Print("Kapasitas ruang biasa (> 0)        : ")
		_, err = fmt.Scan(&sisaBiasa)
		if err == nil && sisaBiasa > 0 {
			valid = true
		} else {
			if err != nil {
				fmt.Scan(&sampah)
			}
			fmt.Println("[ERROR] Masukkan bilangan bulat lebih dari 0!")
		}
	}

	for valid = false; !valid; {
		fmt.Print("Kapasitas ruang isolasi (> 0)      : ")
		_, err = fmt.Scan(&sisaIsolasi)
		if err == nil && sisaIsolasi > 0 {
			valid = true
		} else {
			if err != nil {
				fmt.Scan(&sampah)
			}
			fmt.Println("[ERROR] Masukkan bilangan bulat lebih dari 0!")
		}
	}

	for valid = false; !valid; {
		fmt.Print("Batas jam jaga dokter (menit > 0)  : ")
		_, err = fmt.Scan(&batasWaktu)
		if err == nil && batasWaktu > 0 {
			valid = true
		} else {
			if err != nil {
				fmt.Scan(&sampah)
			}
			fmt.Println("[ERROR] Masukkan bilangan bulat lebih dari 0!")
		}
	}
	sisaWaktu = batasWaktu

	// BLOK 2: Input & Validasi Pasien (While-Loop & Nested Repeat-Until)
	lanjut = "y"
	for lanjut == "y" || lanjut == "Y" {
		fmt.Println("\n--- INPUT DATA PASIEN ---")
		fmt.Print("Nama pasien (1 kata)               : ")
		fmt.Scan(&nama)

		for valid = false; !valid; {
			fmt.Print("Triase (Merah/Kuning/Hijau)        : ")
			fmt.Scan(&triase)
			if triase == "Merah" || triase == "merah" || triase == "MERAH" ||
				triase == "Kuning" || triase == "kuning" || triase == "KUNING" ||
				triase == "Hijau" || triase == "hijau" || triase == "HIJAU" {
				valid = true
			} else {
				fmt.Println("[ERROR] Triase harus Merah, Kuning, atau Hijau!")
			}
		}

		for valid = false; !valid; {
			fmt.Print("Durasi tindakan (menit > 0)        : ")
			_, err = fmt.Scan(&durasi)
			if err == nil && durasi > 0 {
				valid = true
			} else {
				if err != nil {
					fmt.Scan(&sampah)
				}
				fmt.Println("[ERROR] Durasi harus bilangan bulat lebih dari 0!")
			}
		}

		for valid = false; !valid; {
			fmt.Print("Butuh ruang isolasi? (true/false)  : ")
			fmt.Scan(&inputIsolasi)
			if inputIsolasi == "true" || inputIsolasi == "True" || inputIsolasi == "TRUE" {
				isolasi = true
				valid = true
			} else if inputIsolasi == "false" || inputIsolasi == "False" || inputIsolasi == "FALSE" {
				isolasi = false
				valid = true
			} else {
				fmt.Println("[ERROR] Masukkan 'true' atau 'false'!")
			}
		}

		// BLOK 3: Cek Ruang & Anti-Minus Jam Jaga Dokter
		if isolasi {
			ruangAda = sisaIsolasi > 0
		} else {
			ruangAda = sisaBiasa > 0
		}

		if !ruangAda {
			tertunda = tertunda + 1
			fmt.Printf("-> %s TERTUNDA: Ruang yang dibutuhkan sudah penuh.\n", nama)
		} else if durasi > sisaWaktu {
			tertunda = tertunda + 1
			fmt.Printf("-> %s TERTUNDA: Durasi (%d mnt) melebihi sisa jam jaga (%d mnt).\n", nama, durasi, sisaWaktu)
		} else {
			totalTunggu = totalTunggu + waktuBerjalan
			jamTunggu = waktuBerjalan / 60
			menitTunggu = waktuBerjalan % 60
			fmt.Printf("-> %s TERTANGANI (Waktu tunggu: %d menit / %d jam %d menit)\n", nama, waktuBerjalan, jamTunggu, menitTunggu)

			waktuBerjalan = waktuBerjalan + durasi
			sisaWaktu = sisaWaktu - durasi

			if isolasi {
				sisaIsolasi = sisaIsolasi - 1
				pakaiIsolasi = pakaiIsolasi + 1
			} else {
				sisaBiasa = sisaBiasa - 1
			}

			if triase == "Merah" || triase == "merah" || triase == "MERAH" {
				merah = merah + 1
			} else if triase == "Kuning" || triase == "kuning" || triase == "KUNING" {
				kuning = kuning + 1
			} else {
				hijau = hijau + 1
			}
		}

		jamSisa = sisaWaktu / 60
		menitSisa = sisaWaktu % 60
		fmt.Printf("   [Sisa] Biasa: %d | Isolasi: %d | Jam Jaga: %d menit (%d jam %d menit)\n", sisaBiasa, sisaIsolasi, sisaWaktu, jamSisa, menitSisa)

		for valid = false; !valid; {
			fmt.Print("Tambah pasien lagi? (y/n)          : ")
			fmt.Scan(&lanjut)
			if lanjut == "y" || lanjut == "Y" || lanjut == "n" || lanjut == "N" {
				valid = true
			} else {
				fmt.Println("[ERROR] Masukkan 'y' atau 'n'!")
			}
		}
	}

	// BLOK 4: Rekap Akhir Shift & Grafik (Aman dari Pembagian Nol)
	tertangani = merah + kuning + hijau
	if tertangani > 0 {
		rataTunggu = float64(totalTunggu) / float64(tertangani)
	} else {
		rataTunggu = 0.0
	}
	persenWaktu = (float64(waktuBerjalan) / float64(batasWaktu)) * 100.0
	jamTerpakai = waktuBerjalan / 60
	menitTerpakai = waktuBerjalan % 60

	fmt.Println("\n================================================")
	fmt.Println("              REKAP AKHIR SHIFT IGD             ")
	fmt.Println("================================================")
	fmt.Printf("Pasien Tertangani        : %d orang\n", tertangani)
	fmt.Printf("  - Merah  (Prioritas 1) : %d orang\n", merah)
	fmt.Printf("  - Kuning (Prioritas 2) : %d orang\n", kuning)
	fmt.Printf("  - Hijau  (Prioritas 3) : %d orang\n", hijau)
	fmt.Printf("  - Pakai Ruang Isolasi  : %d orang\n", pakaiIsolasi)
	fmt.Printf("Pasien Tertunda          : %d orang\n", tertunda)
	fmt.Printf("Sisa Ruang Biasa         : %d ruang\n", sisaBiasa)
	fmt.Printf("Sisa Ruang Isolasi       : %d ruang\n", sisaIsolasi)
	fmt.Printf("Total Waktu Terpakai     : %d menit (%d jam %d menit / %.2f%%)\n", waktuBerjalan, jamTerpakai, menitTerpakai, persenWaktu)
	fmt.Printf("Sisa Jam Jaga Dokter     : %d / %d menit\n", sisaWaktu, batasWaktu)
	fmt.Printf("Rata-rata Waktu Tunggu   : %.2f menit\n", rataTunggu)
	fmt.Println("------------------------------------------------")
	fmt.Println("Grafik Ringkasan Pasien (1 * = 1 orang):")
	fmt.Print("  Merah   : ")
	for i = 1; i <= merah; i++ {
		fmt.Print("*")
	}
	fmt.Printf(" (%d)\n", merah)
	fmt.Print("  Kuning  : ")
	for i = 1; i <= kuning; i++ {
		fmt.Print("*")
	}
	fmt.Printf(" (%d)\n", kuning)
	fmt.Print("  Hijau   : ")
	for i = 1; i <= hijau; i++ {
		fmt.Print("*")
	}
	fmt.Printf(" (%d)\n", hijau)
	fmt.Print("  Tertunda: ")
	for i = 1; i <= tertunda; i++ {
		fmt.Print("*")
	}
	fmt.Printf(" (%d)\n", tertunda)
	fmt.Println("================================================")
}
