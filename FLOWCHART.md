# Flowchart Program Kalkulator IMT

---

## Bagian 1: Alur Utama (Menu dan Riwayat)

```mermaid
flowchart TD
    Start(["Mulai"]) --> Init["Inisialisasi riwayat kosong dan jalan = true"]
    Init --> LoopJalan{"Apakah jalan == true?"}
    LoopJalan -- "Tidak" --> End(["Selesai"])
    LoopJalan -- "Ya" --> Menu["Tampilkan Menu Utama (1. Hitung IMT, 2. Lihat Riwayat, 3. Keluar) dan input pilihan"]
    Menu --> Cek3{"pilihan == 3?"}
    Cek3 -- "Ya" --> Keluar["Tampilkan pesan terima kasih dan set jalan = false"]
    Keluar --> LoopJalan
    Cek3 -- "Tidak" --> Cek2{"pilihan == 2?"}
    Cek2 -- "Ya" --> HeaderRiwayat["Tampilkan header RIWAYAT PERHITUNGAN"]
    HeaderRiwayat --> CekKosong{"Apakah len(riwayat) == 0?"}
    CekKosong -- "Ya" --> Kosong["Tampilkan 'Belum ada data perhitungan.'"]
    Kosong --> LoopJalan
    CekKosong -- "Tidak" --> LoopRiwayat["Iterasi i = 0 hingga len(riwayat) - 1: tampilkan item ke-(i+1)"]
    LoopRiwayat --> LoopJalan
    Cek2 -- "Tidak" --> Cek1{"pilihan == 1?"}
    Cek1 -- "Ya" --> SubMenu1["Jalankan Bagian 2: Proses Menu 1 (Input, Hitung, dan Simpan)"]
    SubMenu1 --> LoopJalan
    Cek1 -- "Tidak" --> InvalidMenu["Tampilkan 'Input tidak valid. Masukkan angka antara 1 sampai 3.'"]
    InvalidMenu --> LoopJalan
```

---

## Bagian 2: Proses Menu 1 (Input, Hitung, dan Simpan)

```mermaid
flowchart TD
    Start2(["Mulai Proses Menu 1"]) --> InputNama["Input nama (jika kosong, set nama = 'Pengguna')"]
    InputNama --> ValUsia{"Input usia (5 <= usia <= 120)?"}
    ValUsia -- "Tidak" --> ErrUsia["Tampilkan pesan error usia"] --> ValUsia
    ValUsia -- "Ya" --> ValGender{"Input gender ('L' atau 'P', huruf kecil dikonversi)?"}
    ValGender -- "Tidak" --> ErrGender["Tampilkan pesan error gender"] --> ValGender
    ValGender -- "Ya" --> ValBerat{"Input berat badan (10 <= berat <= 350 kg)?"}
    ValBerat -- "Tidak" --> ErrBerat["Tampilkan pesan error berat"] --> ValBerat
    ValBerat -- "Ya" --> ValTinggi{"Input tinggi badan (50 <= tinggi <= 250 cm)?"}
    ValTinggi -- "Tidak" --> ErrTinggi["Tampilkan pesan error tinggi"] --> ValTinggi
    ValTinggi -- "Ya" --> ValTrace{"Input traceInput valid ('y'/'ya' atau 'n'/'tidak'/'')?"}
    ValTrace -- "Tidak" --> ErrTrace["Tampilkan pesan error pilihan trace"] --> ValTrace
    ValTrace -- "Ya" --> HitungIMT["Hitung tinggiMeter = tinggi / 100.0 dan imt = berat / (tinggiMeter * tinggiMeter)"]
    HitungIMT --> HitungBFP["Set faktorJK (1.0 jika L, 0.0 jika P), hitung bfp = (1.20*imt) + (0.23*usia) - (10.8*faktorJK) - 5.4, jika bfp < 0 set bfp = 0"]
    HitungBFP --> CekRemaja{"Apakah usia 5..18 tahun?"}

    CekRemaja -- "Ya (Remaja)" --> AmbangRemaja["Tentukan ambang kurus, normalMax, gemukMax sesuai sub-usia (<=9, <=13, 14-18) dan gender (L/P)"]
    AmbangRemaja --> KatRemaja["Tentukan kategori dan saran Remaja berdasarkan nilai imt"]
    KatRemaja --> BBIRemaja["Hitung imtIdeal = (kurus + normalMax) / 2, bbi = imtIdeal * tinggiMeter^2, metodeBBI = 'Median IMT/U Remaja'"]

    CekRemaja -- "Tidak (Dewasa / Lansia)" --> CekLansia{"Apakah usia >= 60 tahun?"}
    CekLansia -- "Ya (Lansia)" --> KatLansia["Tentukan kategori dan saran Lansia (<18.5 Kurus, <=27.0 Normal/Optimal, >27.0 Obesitas)"]
    CekLansia -- "Tidak (Dewasa)" --> KatDewasa["Tentukan kategori dan saran Dewasa (<17.0, <18.5, <=25.0, <=27.0, >27.0)"]
    KatLansia --> BBIBroca["Hitung dasar = tinggi - 100; jika L: bbi = dasar - 0.10*dasar, jika P: bbi = dasar - 0.15*dasar; metodeBBI = 'Rumus Broca'"]
    KatDewasa --> BBIBroca

    BBIRemaja --> KatLemak["Tentukan kategoriLemak berdasarkan gender dan bfp"]
    BBIBroca --> KatLemak

    KatLemak --> CekTrace{"Apakah traceMode == true?"}
    CekTrace -- "Ya" --> PrintTrace["Tampilkan TRACING VARIABEL (input, tinggiMeter, IMT, bfp, kategori)"] --> PrintHasil
    CekTrace -- "Tidak" --> PrintHasil["Set labelGender ('Laki-laki' atau 'Perempuan') dan tampilkan HASIL PERHITUNGAN"]
    PrintHasil --> Simpan["Buat dataBaru (RiwayatHitung) dan tambahkan ke slice riwayat"]
    Simpan --> End2(["Kembali ke Alur Utama"])
```
