package main

import "fmt"

type RiwayatHitung struct {
	Nama       string
	Usia       int
	Gender     string
	Berat      float64
	Tinggi     float64
	IMT        float64
	Kategori   string
	LemakTubuh float64
}

func main() {
	var riwayat []RiwayatHitung
	var dataBaru RiwayatHitung
	var jalan bool = true
	var usiaValid, genderValid, beratValid, tinggiValid bool 
	var traceMode, traceValid bool
	var pilihan, usia int
	var nama, gender, traceInput, kategori, saran string 
	var metodeBBI, kategoriLemak, labelGender string
	var berat, tinggi, tinggiMeter, imt, faktorJK, bfp, bbi float64
	var kurus, normalMax, gemukMax, imtIdeal, dasar float64

	for jalan {
		fmt.Println("")
		fmt.Println("========================================")
		fmt.Println("   KALKULATOR IMT")
		fmt.Println("========================================")
		fmt.Println("1. Hitung IMT")
		fmt.Println("2. Lihat Riwayat Perhitungan")
		fmt.Println("3. Keluar")

		pilihan = 0
		fmt.Print("Pilih menu (1-3): ")
		fmt.Scanln(&pilihan)

		if pilihan == 3 {
			fmt.Println("Terima kasih! Jaga kesehatan!")
			jalan = false

		} else if pilihan == 2 {
			fmt.Println("")
			fmt.Println("--- RIWAYAT PERHITUNGAN ---")
			if len(riwayat) == 0 {
				fmt.Println("Belum ada data perhitungan.")
			} else {
				for i := 0; i < len(riwayat); i++ {
					item := riwayat[i]
					fmt.Print(i+1, ". ", item.Nama, " (", item.Usia, " th, ", item.Gender, ") | ")
					fmt.Printf("BB: %.1f kg, TB: %.1f cm -> IMT: %.2f ", item.Berat, item.Tinggi, item.IMT)
					fmt.Printf("[%s] | Lemak: %.1f%%\n", item.Kategori, item.LemakTubuh)
				}
			}

		} else if pilihan == 1 {
			nama = ""
			fmt.Print("Nama (opsional, enter untuk lewati): ")
			fmt.Scanln(&nama)
			if nama == "" {
				nama = "Pengguna"
			}

			usiaValid = false
			for !usiaValid {
				usia = 0
				fmt.Print("Masukkan usia: ")
				fmt.Scanln(&usia)
				if usia >= 5 && usia <= 120 {
					usiaValid = true
				} else {
					fmt.Println("Input tidak valid. Masukkan angka antara 5 sampai 120.")
				}
			}

			genderValid = false
			for !genderValid {
				gender = ""
				fmt.Print("Jenis kelamin (L = Laki-laki, P = Perempuan): ")
				fmt.Scanln(&gender)
				if gender == "l" {
					gender = "L"
				} else if gender == "p" {
					gender = "P"
				}

				if gender == "L" || gender == "P" {
					genderValid = true
				} else {
					fmt.Println("Input tidak valid. Ketik L atau P.")
				}
			}

			beratValid = false
			for !beratValid {
				berat = 0
				fmt.Print("Masukkan berat badan (kg): ")
				fmt.Scanln(&berat)
				if berat >= 10 && berat <= 350 {
					beratValid = true
				} else {
					fmt.Println("Input tidak valid. Masukkan angka antara 10 sampai 350.")
				}
			}

			tinggiValid = false
			for !tinggiValid {
				tinggi = 0
				fmt.Print("Masukkan tinggi badan (cm): ")
				fmt.Scanln(&tinggi)
				if tinggi >= 50 && tinggi <= 250 {
					tinggiValid = true
				} else {
					fmt.Println("Input tidak valid. Masukkan angka antara 50 sampai 250.")
				}
			}

			traceValid = false
			for !traceValid {
				traceInput = ""
				fmt.Print("Tampilkan tracing langkah perhitungan? (y/n): ")
				fmt.Scanln(&traceInput)
				if traceInput == "y" || traceInput == "Y" || traceInput == "ya" || traceInput == "YA" {
					traceMode = true
					traceValid = true
				} else if traceInput == "n" || traceInput == "N" || traceInput == "tidak" || traceInput == "" {
					traceMode = false
					traceValid = true
				} else {
					fmt.Println("Ketik 'y' untuk ya atau 'n' untuk tidak.")
				}
			}

			tinggiMeter = tinggi / 100.0
			imt = berat / (tinggiMeter * tinggiMeter)

			faktorJK = 0.0
			if gender == "L" {
				faktorJK = 1.0
			}
			bfp = (1.20 * imt) + (0.23 * float64(usia)) - (10.8 * faktorJK) - 5.4
			if bfp < 0 {
				bfp = 0
			}

			if usia >= 5 && usia <= 18 {
				if usia <= 9 {
					if gender == "L" {
						kurus, normalMax, gemukMax = 13.8, 17.9, 19.8
					} else {
						kurus, normalMax, gemukMax = 13.5, 17.7, 19.7
					}
				} else if usia <= 13 {
					if gender == "L" {
						kurus, normalMax, gemukMax = 14.9, 20.4, 23.0
					} else {
						kurus, normalMax, gemukMax = 14.8, 20.8, 23.5
					}
				} else {
					if gender == "L" {
						kurus, normalMax, gemukMax = 16.5, 23.2, 26.2
					} else {
						kurus, normalMax, gemukMax = 16.3, 23.4, 26.5
					}
				}

				if imt < kurus {
					kategori = "Gizi Kurang (Remaja)"
					saran = "Perbanyak asupan gizi seimbang dan protein untuk mendukung pertumbuhan."
				} else if imt <= normalMax {
					kategori = "Gizi Baik / Normal (Remaja)"
					saran = "Pertahankan pola makan sehat dan aktivitas fisik rutin."
				} else if imt <= gemukMax {
					kategori = "Gizi Lebih / Overweight (Remaja)"
					saran = "Kurangi makanan dan minuman manis, serta perbanyak olahraga."
				} else {
					kategori = "Obesitas (Remaja)"
					saran = "Sebaiknya konsultasi ke dokter/ahli gizi untuk pengaturan pola makan."
				}

				imtIdeal = (kurus + normalMax) / 2
				bbi = imtIdeal * tinggiMeter * tinggiMeter
				metodeBBI = "Median IMT/U Remaja"

			} else {
				if usia >= 60 {
					if imt < 18.5 {
						kategori = "Kurus (Lansia)"
						saran = "Tingkatkan asupan protein dan nutrisi."
					} else if imt <= 27.0 {
						kategori = "Normal / Optimal (Lansia)"
						saran = "Jaga pola makan bergizi, cukup minum air, dan tetap aktif bergerak."
					} else {
						kategori = "Obesitas (Lansia)"
						saran = "Kontrol porsi makan dan lakukan aktivitas ringan seperti jalan kaki."
					}
				} else {
					if imt < 17.0 {
						kategori = "Sangat Kurus (Kekurangan BB Berat)"
						saran = "Tingkatkan asupan kalori bergizi dan konsultasi medis bila perlu."
					} else if imt < 18.5 {
						kategori = "Kurus (Kekurangan BB Ringan)"
						saran = "Perbanyak mengkonsumsi karbohidrat kompleks dan protein."
					} else if imt <= 25.0 {
						kategori = "Normal"
						saran = "Berat badan ideal. Pertahankan gaya hidup sehat dan makan seimbang."
					} else if imt <= 27.0 {
						kategori = "Gemuk (Kelebihan BB Ringan)"
						saran = "Mulai atur defisit kalori ringan dan olahraga."
					} else {
						kategori = "Obesitas (Kelebihan BB Berat)"
						saran = "Konsultasikan program penurunan berat badan bersama ahli medis."
					}
				}

				dasar = tinggi - 100
				if gender == "L" {
					bbi = dasar - (dasar * 0.10)
				} else {
					bbi = dasar - (dasar * 0.15)
				}
				metodeBBI = "Rumus Broca"
			}

			if gender == "L" {
				if bfp < 8 {
					kategoriLemak = "Sangat Rendah"
				} else if bfp <= 20 {
					kategoriLemak = "Ideal / Sehat"
				} else if bfp <= 25 {
					kategoriLemak = "Cukup Tinggi"
				} else {
					kategoriLemak = "Tinggi"
				}
			} else {
				if bfp < 15 {
					kategoriLemak = "Sangat Rendah"
				} else if bfp <= 28 {
					kategoriLemak = "Ideal / Sehat"
				} else if bfp <= 33 {
					kategoriLemak = "Cukup Tinggi"
				} else {
					kategoriLemak = "Tinggi"
				}
			}

			if traceMode {
				fmt.Println("")
				fmt.Println("--- [TRACING VARIABEL] ---")
				fmt.Println("Input       : usia =", usia, ", gender =", gender, ", berat =", berat, "kg, tinggi =", tinggi, "cm")
				fmt.Printf("Tinggi (m)  : %.1f / 100 = %.2f m\n", tinggi, tinggiMeter)
				fmt.Printf("Hitung IMT  : %.1f / (%.2f * %.2f) = %.2f\n", berat, tinggiMeter, tinggiMeter, imt)
				fmt.Printf("Lemak Tubuh : (1.20*%.2f) + (0.23*%d) - (10.8*%.0f) - 5.4 = %.2f%%\n",
					imt, usia, faktorJK, bfp)
				fmt.Println("Hasil       : usia", usia, "& gender", gender, "-> Kategori", kategori)
				fmt.Println("--------------------------")
			}

			labelGender = "Laki-laki"
			if gender == "P" {
				labelGender = "Perempuan"
			}

			fmt.Println("")
			fmt.Println("--- HASIL PERHITUNGAN ---")
			fmt.Println("Nama              :", nama)
			fmt.Println("Usia / Gender     :", usia, "tahun /", labelGender)
			fmt.Printf("IMT Anda          : %.2f kg/m^2\n", imt)
			fmt.Println("Kategori IMT      :", kategori)
			fmt.Printf("Berat Badan Ideal : %.1f kg (%s)\n", bbi, metodeBBI)
			fmt.Printf("Estimasi Lemak    : %.1f%% (%s)\n", bfp, kategoriLemak)
			fmt.Println("Saran             :", saran)

			dataBaru = RiwayatHitung{
				Nama:       nama,
				Usia:       usia,
				Gender:     labelGender,
				Berat:      berat,
				Tinggi:     tinggi,
				IMT:        imt,
				Kategori:   kategori,
				LemakTubuh: bfp,
			}
			riwayat = append(riwayat, dataBaru)

		} else {
			fmt.Println("Input tidak valid. Masukkan angka antara 1 sampai 3.")
		}
	}
}
