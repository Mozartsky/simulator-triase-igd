# Pseudocode: Program Simulasi Pengelolaan Antrean IGD

Mengikuti standar notasi algoritmik **Universitas Telkom (Pengenalan Pemrograman / BKPP)**: `program`, `kamus`, `algoritma`, tanda panah `←`, `div`, `mod`, `real(...)`, `repeat ... until`, `while ... do ... endwhile`, `for ... to ... do ... endfor`, `if ... then ... endif`, dan `endprogram`.

> **Catatan notasi:** `output(...)` mencetak teks/nilai ke layar; khusus `output("*")` di dalam perulangan `for` dicetak sebaris tanpa pindah baris (setara `fmt.Print("*")`).

```text
program Simulasi_Antrean_IGD
kamus
    sisaBiasa, sisaIsolasi, batasWaktu, sisaWaktu, durasi, i : integer
    waktuBerjalan, totalTunggu, merah, kuning, hijau : integer
    pakaiIsolasi, tertunda, tertangani : integer
    jamTunggu, menitTunggu, jamSisa, menitSisa, jamTerpakai, menitTerpakai : integer
    nama, triase, inputIsolasi, lanjut : string
    isolasi, ruangAda, valid : boolean
    rataTunggu, persenWaktu : real

algoritma
    waktuBerjalan ← 0
    totalTunggu ← 0
    merah ← 0
    kuning ← 0
    hijau ← 0
    pakaiIsolasi ← 0
    tertunda ← 0

    valid ← false
    repeat
        output("Kapasitas ruang biasa (> 0) : ")
        input(sisaBiasa)
        if sisaBiasa > 0 then
            valid ← true
        else
            output("[ERROR] Masukkan bilangan bulat lebih dari 0!")
        endif
    until valid == true

    valid ← false
    repeat
        output("Kapasitas ruang isolasi (> 0) : ")
        input(sisaIsolasi)
        if sisaIsolasi > 0 then
            valid ← true
        else
            output("[ERROR] Masukkan bilangan bulat lebih dari 0!")
        endif
    until valid == true

    valid ← false
    repeat
        output("Batas jam jaga dokter (menit > 0) : ")
        input(batasWaktu)
        if batasWaktu > 0 then
            valid ← true
        else
            output("[ERROR] Masukkan bilangan bulat lebih dari 0!")
        endif
    until valid == true

    sisaWaktu ← batasWaktu

    lanjut ← "y"
    while lanjut == "y" or lanjut == "Y" do
        output("Nama pasien (1 kata) : ")
        input(nama)

        valid ← false
        repeat
            output("Triase (Merah/Kuning/Hijau) : ")
            input(triase)
            if triase == "Merah" or triase == "merah" or triase == "MERAH" or
               triase == "Kuning" or triase == "kuning" or triase == "KUNING" or
               triase == "Hijau" or triase == "hijau" or triase == "HIJAU" then
                valid ← true
            else
                output("[ERROR] Triase harus Merah, Kuning, atau Hijau!")
            endif
        until valid == true

        valid ← false
        repeat
            output("Durasi tindakan (menit > 0) : ")
            input(durasi)
            if durasi > 0 then
                valid ← true
            else
                output("[ERROR] Durasi harus bilangan bulat lebih dari 0!")
            endif
        until valid == true

        valid ← false
        repeat
            output("Butuh ruang isolasi? (true/false) : ")
            input(inputIsolasi)
            if inputIsolasi == "true" or inputIsolasi == "True" or inputIsolasi == "TRUE" then
                isolasi ← true
                valid ← true
            else if inputIsolasi == "false" or inputIsolasi == "False" or inputIsolasi == "FALSE" then
                isolasi ← false
                valid ← true
            else
                output("[ERROR] Masukkan 'true' atau 'false'!")
            endif
        until valid == true

        if isolasi == true then
            ruangAda ← sisaIsolasi > 0
        else
            ruangAda ← sisaBiasa > 0
        endif

        if not ruangAda then
            tertunda ← tertunda + 1
            output(nama, "TERTUNDA: Ruang yang dibutuhkan sudah penuh.")
        else if durasi > sisaWaktu then
            tertunda ← tertunda + 1
            output(nama, "TERTUNDA: Durasi melebihi sisa jam jaga.")
        else
            totalTunggu ← totalTunggu + waktuBerjalan
            jamTunggu ← waktuBerjalan div 60
            menitTunggu ← waktuBerjalan mod 60
            output(nama, "TERTANGANI (Waktu tunggu:", waktuBerjalan, "menit /", jamTunggu, "jam", menitTunggu, "menit)")

            waktuBerjalan ← waktuBerjalan + durasi
            sisaWaktu ← sisaWaktu - durasi

            if isolasi == true then
                sisaIsolasi ← sisaIsolasi - 1
                pakaiIsolasi ← pakaiIsolasi + 1
            else
                sisaBiasa ← sisaBiasa - 1
            endif

            if triase == "Merah" or triase == "merah" or triase == "MERAH" then
                merah ← merah + 1
            else if triase == "Kuning" or triase == "kuning" or triase == "KUNING" then
                kuning ← kuning + 1
            else
                hijau ← hijau + 1
            endif
        endif

        jamSisa ← sisaWaktu div 60
        menitSisa ← sisaWaktu mod 60
        output("[Sisa] Biasa:", sisaBiasa, "| Isolasi:", sisaIsolasi, "| Jam Jaga:", sisaWaktu, "menit (", jamSisa, "jam", menitSisa, "menit)")

        valid ← false
        repeat
            output("Tambah pasien lagi? (y/n) : ")
            input(lanjut)
            if lanjut == "y" or lanjut == "Y" or lanjut == "n" or lanjut == "N" then
                valid ← true
            else
                output("[ERROR] Masukkan 'y' atau 'n'!")
            endif
        until valid == true
    endwhile

    tertangani ← merah + kuning + hijau
    if tertangani > 0 then
        rataTunggu ← real(totalTunggu) / real(tertangani)
    else
        rataTunggu ← 0.0
    endif
    persenWaktu ← (real(waktuBerjalan) / real(batasWaktu)) * 100.0
    jamTerpakai ← waktuBerjalan div 60
    menitTerpakai ← waktuBerjalan mod 60

    output("REKAP AKHIR SHIFT IGD")
    output("Pasien Tertangani :", tertangani)
    output("  - Merah  (Prioritas 1) :", merah)
    output("  - Kuning (Prioritas 2) :", kuning)
    output("  - Hijau  (Prioritas 3) :", hijau)
    output("  - Pakai Ruang Isolasi  :", pakaiIsolasi)
    output("Pasien Tertunda :", tertunda)
    output("Sisa Ruang Biasa :", sisaBiasa)
    output("Sisa Ruang Isolasi :", sisaIsolasi)
    output("Total Waktu Terpakai :", waktuBerjalan, "menit (", jamTerpakai, "jam", menitTerpakai, "menit /", persenWaktu, "%)")
    output("Sisa Jam Jaga Dokter :", sisaWaktu, "/", batasWaktu, "menit")
    output("Rata-rata Waktu Tunggu :", rataTunggu, "menit")
    output("Grafik Ringkasan Pasien (1 * = 1 orang):")
    output("  Merah : ")
    for i ← 1 to merah do
        output("*")
    endfor
    output("  Kuning : ")
    for i ← 1 to kuning do
        output("*")
    endfor
    output("  Hijau : ")
    for i ← 1 to hijau do
        output("*")
    endfor
    output("  Tertunda : ")
    for i ← 1 to tertunda do
        output("*")
    endfor
endprogram
```
