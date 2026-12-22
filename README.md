# Program Kalkulator IMT (Indeks Massa Tubuh) berdasarkan Jenis Kelamin dan Usia

**Tugas Proyek dari Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman (CII-1A3)**

Fakultas Informatika (FIF)  
Program Studi S1 Teknologi Informasi  
Universitas Telkom  
*(TA 2026/2027, Semester Ganjil)*

### Anggota Kelompok
1. Melsy Dwi Aryanto (110022600196)
2. Odelia Rafa Nareswari (110022600147)
3. Violetta Erika Christy (110022630027)

---

Program CLI **Kalkulator Indeks Massa Tubuh (IMT)** berbasis bahasa Go untuk menghitung IMT, estimasi persentase lemak tubuh (*Body Fat Percentage*), berat badan ideal (BBI), serta menyimpan riwayat perhitungan selama sesi berjalan.

## Fitur

- **Perhitungan IMT**: Menghitung nilai IMT beserta kategorinya sesuai kelompok usia:
  - **Anak & Remaja (5–18 tahun)**: Kategori Gizi Kurang, Gizi Baik/Normal, Gizi Lebih/Overweight, dan Obesitas, dengan BBI menggunakan *Median IMT/U Remaja*.
  - **Dewasa (19–59 tahun)**: Kategori Sangat Kurus, Kurus, Normal, Gemuk, dan Obesitas, dengan BBI menggunakan *Rumus Broca*.
  - **Lansia (60+ tahun)**: Kategori Kurus, Normal/Optimal, dan Obesitas, dengan BBI menggunakan *Rumus Broca*.
- **Estimasi Lemak Tubuh**: Menghitung perkiraan persentase lemak tubuh berdasarkan IMT, usia, dan jenis kelamin.
- **Mode Tracing**: Opsi untuk menampilkan langkah perhitungan variabel secara detail.
- **Riwayat Perhitungan**: Melihat daftar hasil perhitungan yang telah dilakukan dalam satu sesi.

## Cara Menjalankan

Pastikan [Go](https://go.dev/) sudah terpasang di sistem Anda.

```bash
go run main.go
```
