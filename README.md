# Aplikasi Pengelolaan Penyewaan Kendaraan

Aplikasi berbasis terminal menggunakan bahasa pemrograman Go (Golang) untuk mengelola transaksi penyewaan kendaraan serta menghitung diskon dan denda keterlambatan.

## Fitur
- Transaksi penyewaan kendaraan
- Pilihan motor, mobil, dan mobil premium
- Perhitungan tarif berdasarkan durasi
- Diskon berdasarkan lama penyewaan
- Denda keterlambatan
- Perhitungan total pembayaran
- Riwayat transaksi selama program berjalan

## Ketentuan tarif
| Kendaraan | Tarif per hari |
|---|---:|
| Motor | Rp75.000 |
| Mobil | Rp250.000 |
| Mobil Premium | Rp500.000 |

## Ketentuan diskon
- 1–6 hari: 0%
- 7–13 hari: 10%
- 14 hari atau lebih: 15%

## Ketentuan denda
Denda sebesar 25% dari tarif harian kendaraan untuk setiap hari keterlambatan.

## Cara menjalankan
1. Pastikan Go sudah terpasang.
2. Buka terminal pada folder proyek.
3. Jalankan perintah:

```bash
go run main.go
```

## Materi pemrograman
Program menerapkan tipe data, percabangan `if-else`, `switch-case`, perulangan `for`, array, dan function.

## Catatan
- Data transaksi disimpan sementara di memori dan akan hilang saat program ditutup.
- Nama penyewa pada versi ini dimasukkan tanpa spasi karena menggunakan `fmt.Scan`.
- Kapasitas penyimpanan adalah 100 transaksi.

## Identitas penyusun
- Nama:
- NIM:
- Kelas:
- Program Studi: S1 Teknologi Informasi
