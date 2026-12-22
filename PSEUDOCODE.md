# Pseudocode Program Kalkulator IMT

```text
program Kalkulator_IMT

kamus
    type RiwayatHitung : record <
        Nama       : string,
        Usia       : integer,
        Gender     : string,
        Berat      : real,
        Tinggi     : real,
        IMT        : real,
        Kategori   : string,
        LemakTubuh : real
    >

    riwayat                                    : array dinamis of RiwayatHitung
    dataBaru, item                             : RiwayatHitung
    jalan                                      : boolean
    usiaValid, genderValid                     : boolean
    beratValid, tinggiValid                    : boolean
    traceMode, traceValid                      : boolean
    pilihan, usia, i                           : integer
    nama, gender, traceInput, kategori, saran  : string
    metodeBBI, kategoriLemak, labelGender      : string
    berat, tinggi, tinggiMeter, imt            : real
    faktorJK, bfp, bbi                         : real
    kurus, normalMax, gemukMax                 : real
    imtIdeal, dasar                            : real

algoritma
    jalan <- true

    while jalan do
        output("")
        output("========================================")
        output("   KALKULATOR IMT")
        output("========================================")
        output("1. Hitung IMT")
        output("2. Lihat Riwayat Perhitungan")
        output("3. Keluar")

        pilihan <- 0
        output("Pilih menu (1-3): ")
        input(pilihan)

        if pilihan = 3 then
            output("Terima kasih! Jaga kesehatan!")
            jalan <- false

        else if pilihan = 2 then
            output("")
            output("--- RIWAYAT PERHITUNGAN ---")
            if panjang(riwayat) = 0 then
                output("Belum ada data perhitungan.")
            else
                for i <- 0 to panjang(riwayat) - 1 do
                    item <- riwayat[i]
                    output(i + 1, ". ", item.Nama, " (", item.Usia, " th, ", item.Gender, ") | ",
                           "BB: ", item.Berat, " kg, TB: ", item.Tinggi, " cm -> IMT: ", item.IMT,
                           " [", item.Kategori, "] | Lemak: ", item.LemakTubuh, "%")
                endfor
            endif

        else if pilihan = 1 then
            nama <- ""
            output("Nama (opsional, enter untuk lewati): ")
            input(nama)
            if nama = "" then
                nama <- "Pengguna"
            endif

            // Validasi Usia
            usiaValid <- false
            while not usiaValid do
                usia <- 0
                output("Masukkan usia: ")
                input(usia)
                if usia >= 5 and usia <= 120 then
                    usiaValid <- true
                else
                    output("Input tidak valid. Masukkan angka antara 5 sampai 120.")
                endif
            endwhile

            // Validasi Jenis Kelamin
            genderValid <- false
            while not genderValid do
                gender <- ""
                output("Jenis kelamin (L = Laki-laki, P = Perempuan): ")
                input(gender)
                if gender = "l" then
                    gender <- "L"
                else if gender = "p" then
                    gender <- "P"
                endif

                if gender = "L" or gender = "P" then
                    genderValid <- true
                else
                    output("Input tidak valid. Ketik L atau P.")
                endif
            endwhile

            // Validasi Berat Badan
            beratValid <- false
            while not beratValid do
                berat <- 0
                output("Masukkan berat badan (kg): ")
                input(berat)
                if berat >= 10 and berat <= 350 then
                    beratValid <- true
                else
                    output("Input tidak valid. Masukkan angka antara 10 sampai 350.")
                endif
            endwhile

            // Validasi Tinggi Badan
            tinggiValid <- false
            while not tinggiValid do
                tinggi <- 0
                output("Masukkan tinggi badan (cm): ")
                input(tinggi)
                if tinggi >= 50 and tinggi <= 250 then
                    tinggiValid <- true
                else
                    output("Input tidak valid. Masukkan angka antara 50 sampai 250.")
                endif
            endwhile

            // Validasi Mode Tracing
            traceValid <- false
            while not traceValid do
                traceInput <- ""
                output("Tampilkan tracing langkah perhitungan? (y/n): ")
                input(traceInput)
                if traceInput = "y" or traceInput = "Y" or traceInput = "ya" or traceInput = "YA" then
                    traceMode <- true
                    traceValid <- true
                else if traceInput = "n" or traceInput = "N" or traceInput = "tidak" or traceInput = "" then
                    traceMode <- false
                    traceValid <- true
                else
                    output("Ketik 'y' untuk ya atau 'n' untuk tidak.")
                endif
            endwhile

            // Perhitungan IMT dan Persentase Lemak Tubuh (BFP)
            tinggiMeter <- tinggi / 100.0
            imt <- berat / (tinggiMeter * tinggiMeter)

            faktorJK <- 0.0
            if gender = "L" then
                faktorJK <- 1.0
            endif
            bfp <- (1.20 * imt) + (0.23 * usia) - (10.8 * faktorJK) - 5.4
            if bfp < 0 then
                bfp <- 0
            endif

            // Penentuan Kategori IMT dan Berat Badan Ideal (BBI)
            if usia >= 5 and usia <= 18 then
                if usia <= 9 then
                    if gender = "L" then
                        kurus <- 13.8; normalMax <- 17.9; gemukMax <- 19.8
                    else
                        kurus <- 13.5; normalMax <- 17.7; gemukMax <- 19.7
                    endif
                else if usia <= 13 then
                    if gender = "L" then
                        kurus <- 14.9; normalMax <- 20.4; gemukMax <- 23.0
                    else
                        kurus <- 14.8; normalMax <- 20.8; gemukMax <- 23.5
                    endif
                else
                    if gender = "L" then
                        kurus <- 16.5; normalMax <- 23.2; gemukMax <- 26.2
                    else
                        kurus <- 16.3; normalMax <- 23.4; gemukMax <- 26.5
                    endif
                endif

                if imt < kurus then
                    kategori <- "Gizi Kurang (Remaja)"
                    saran <- "Perbanyak asupan gizi seimbang dan protein untuk mendukung pertumbuhan."
                else if imt <= normalMax then
                    kategori <- "Gizi Baik / Normal (Remaja)"
                    saran <- "Pertahankan pola makan sehat dan aktivitas fisik rutin."
                else if imt <= gemukMax then
                    kategori <- "Gizi Lebih / Overweight (Remaja)"
                    saran <- "Kurangi makanan dan minuman manis, serta perbanyak olahraga."
                else
                    kategori <- "Obesitas (Remaja)"
                    saran <- "Sebaiknya konsultasi ke dokter/ahli gizi untuk pengaturan pola makan."
                endif

                imtIdeal <- (kurus + normalMax) / 2
                bbi <- imtIdeal * tinggiMeter * tinggiMeter
                metodeBBI <- "Median IMT/U Remaja"

            else
                if usia >= 60 then
                    if imt < 18.5 then
                        kategori <- "Kurus (Lansia)"
                        saran <- "Tingkatkan asupan protein dan nutrisi."
                    else if imt <= 27.0 then
                        kategori <- "Normal / Optimal (Lansia)"
                        saran <- "Jaga pola makan bergizi, cukup minum air, dan tetap aktif bergerak."
                    else
                        kategori <- "Obesitas (Lansia)"
                        saran <- "Kontrol porsi makan dan lakukan aktivitas ringan seperti jalan kaki."
                    endif
                else
                    if imt < 17.0 then
                        kategori <- "Sangat Kurus (Kekurangan BB Berat)"
                        saran <- "Tingkatkan asupan kalori bergizi dan konsultasi medis bila perlu."
                    else if imt < 18.5 then
                        kategori <- "Kurus (Kekurangan BB Ringan)"
                        saran <- "Perbanyak mengkonsumsi karbohidrat kompleks dan protein."
                    else if imt <= 25.0 then
                        kategori <- "Normal"
                        saran <- "Berat badan ideal. Pertahankan gaya hidup sehat dan makan seimbang."
                    else if imt <= 27.0 then
                        kategori <- "Gemuk (Kelebihan BB Ringan)"
                        saran <- "Mulai atur defisit kalori ringan dan olahraga."
                    else
                        kategori <- "Obesitas (Kelebihan BB Berat)"
                        saran <- "Konsultasikan program penurunan berat badan bersama ahli medis."
                    endif
                endif

                dasar <- tinggi - 100
                if gender = "L" then
                    bbi <- dasar - (dasar * 0.10)
                else
                    bbi <- dasar - (dasar * 0.15)
                endif
                metodeBBI <- "Rumus Broca"
            endif

            // Penentuan Kategori Lemak Tubuh
            if gender = "L" then
                if bfp < 8 then
                    kategoriLemak <- "Sangat Rendah"
                else if bfp <= 20 then
                    kategoriLemak <- "Ideal / Sehat"
                else if bfp <= 25 then
                    kategoriLemak <- "Cukup Tinggi"
                else
                    kategoriLemak <- "Tinggi"
                endif
            else
                if bfp < 15 then
                    kategoriLemak <- "Sangat Rendah"
                else if bfp <= 28 then
                    kategoriLemak <- "Ideal / Sehat"
                else if bfp <= 33 then
                    kategoriLemak <- "Cukup Tinggi"
                else
                    kategoriLemak <- "Tinggi"
                endif
            endif

            // Mode Tracing
            if traceMode then
                output("")
                output("--- [TRACING VARIABEL] ---")
                output("Input       : usia = ", usia, ", gender = ", gender, ", berat = ", berat, " kg, tinggi = ", tinggi, " cm")
                output("Tinggi (m)  : ", tinggi, " / 100 = ", tinggiMeter, " m")
                output("Hitung IMT  : ", berat, " / (", tinggiMeter, " * ", tinggiMeter, ") = ", imt)
                output("Lemak Tubuh : (1.20*", imt, ") + (0.23*", usia, ") - (10.8*", faktorJK, ") - 5.4 = ", bfp, "%")
                output("Hasil       : usia ", usia, " & gender ", gender, " -> Kategori ", kategori)
                output("--------------------------")
            endif

            // Output Hasil Perhitungan
            labelGender <- "Laki-laki"
            if gender = "P" then
                labelGender <- "Perempuan"
            endif

            output("")
            output("--- HASIL PERHITUNGAN ---")
            output("Nama              :", nama)
            output("Usia / Gender     :", usia, "tahun /", labelGender)
            output("IMT Anda          :", imt, "kg/m^2")
            output("Kategori IMT      :", kategori)
            output("Berat Badan Ideal :", bbi, "kg (", metodeBBI, ")")
            output("Estimasi Lemak    :", bfp, "% (", kategoriLemak, ")")
            output("Saran             :", saran)

            // Simpan ke Riwayat
            dataBaru <- RiwayatHitung(nama, usia, labelGender, berat, tinggi, imt, kategori, bfp)
            tambah(riwayat, dataBaru)

        else
            output("Input tidak valid. Masukkan angka antara 1 sampai 3.")
        endif
    endwhile
endprogram
```
