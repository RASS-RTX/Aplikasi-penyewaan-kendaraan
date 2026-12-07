package main

import "fmt"

const maxTransaksi = 100

func hitungTarif(jenis int) int {
	switch jenis {
	case 1:
		return 75000
	case 2:
		return 250000
	case 3:
		return 500000
	default:
		return 0
	}
}

func namaKendaraan(jenis int) string {
	switch jenis {
	case 1:
		return "Motor"
	case 2:
		return "Mobil"
	case 3:
		return "Mobil Premium"
	default:
		return "Tidak diketahui"
	}
}

func hitungDiskon(biayaSewa int, durasi int) float64 {
	if durasi >= 14 {
		return float64(biayaSewa) * 0.15
	} else if durasi >= 7 {
		return float64(biayaSewa) * 0.10
	}
	return 0
}

func hitungDenda(tarif int, terlambat int) float64 {
	if terlambat > 0 {
		return float64(tarif) * 0.25 * float64(terlambat)
	}
	return 0
}

func hitungTotal(biaya int, diskon float64, denda float64) float64 {
	return float64(biaya) - diskon + denda
}

func main() {
	var pilihan int
	jumlahTransaksi := 0

	var nama [maxTransaksi]string
	var jenis [maxTransaksi]int
	var durasi [maxTransaksi]int
	var terlambat [maxTransaksi]int
	var biayaSewa [maxTransaksi]int
	var diskon [maxTransaksi]float64
	var denda [maxTransaksi]float64
	var total [maxTransaksi]float64
	var statusTerlambat [maxTransaksi]bool

	for {
		fmt.Println("\n===================================")
		fmt.Println("  APLIKASI PENYEWAAN KENDARAAN")
		fmt.Println("===================================")
		fmt.Println("1. Transaksi Penyewaan")
		fmt.Println("2. Riwayat Transaksi")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih menu: ")

		if _, err := fmt.Scan(&pilihan); err != nil {
			fmt.Println("Input menu harus berupa angka. Program dihentikan.")
			return
		}

		switch pilihan {
		case 1:
			if jumlahTransaksi >= maxTransaksi {
				fmt.Println("Kapasitas transaksi sudah penuh!")
				continue
			}

			i := jumlahTransaksi
			fmt.Println("\n--- DATA PENYEWA ---")
			fmt.Print("Nama penyewa (tanpa spasi): ")
			if _, err := fmt.Scan(&nama[i]); err != nil {
				fmt.Println("Input nama tidak valid.")
				return
			}

			fmt.Println("\nPilih kendaraan:")
			fmt.Println("1. Motor - Rp75.000/hari")
			fmt.Println("2. Mobil - Rp250.000/hari")
			fmt.Println("3. Mobil Premium - Rp500.000/hari")

			for {
				fmt.Print("Pilihan kendaraan: ")
				if _, err := fmt.Scan(&jenis[i]); err != nil {
					fmt.Println("Input harus berupa angka. Program dihentikan.")
					return
				}
				if jenis[i] >= 1 && jenis[i] <= 3 {
					break
				}
				fmt.Println("Pilihan kendaraan tidak valid!")
			}

			tarif := hitungTarif(jenis[i])

			for {
				fmt.Print("Durasi penyewaan (hari): ")
				if _, err := fmt.Scan(&durasi[i]); err != nil {
					fmt.Println("Input harus berupa angka. Program dihentikan.")
					return
				}
				if durasi[i] > 0 {
					break
				}
				fmt.Println("Durasi harus lebih dari 0!")
			}

			biayaSewa[i] = tarif * durasi[i]
			diskon[i] = hitungDiskon(biayaSewa[i], durasi[i])

			for {
				fmt.Print("Jumlah hari keterlambatan: ")
				if _, err := fmt.Scan(&terlambat[i]); err != nil {
					fmt.Println("Input harus berupa angka. Program dihentikan.")
					return
				}
				if terlambat[i] >= 0 {
					break
				}
				fmt.Println("Keterlambatan tidak boleh negatif!")
			}

			statusTerlambat[i] = terlambat[i] > 0
			denda[i] = hitungDenda(tarif, terlambat[i])
			total[i] = hitungTotal(biayaSewa[i], diskon[i], denda[i])
			jumlahTransaksi++

			fmt.Println("\n===================================")
			fmt.Println("       RINCIAN PEMBAYARAN")
			fmt.Println("===================================")
			fmt.Println("Nama penyewa :", nama[i])
			fmt.Println("Kendaraan    :", namaKendaraan(jenis[i]))
			fmt.Println("Durasi       :", durasi[i], "hari")
			fmt.Printf("Tarif harian : Rp%d\n", tarif)
			fmt.Printf("Biaya sewa   : Rp%d\n", biayaSewa[i])
			fmt.Printf("Diskon       : Rp%.0f\n", diskon[i])

			if statusTerlambat[i] {
				fmt.Println("Status       : Terlambat")
			} else {
				fmt.Println("Status       : Tepat waktu")
			}

			fmt.Println("Hari terlambat:", terlambat[i])
			fmt.Printf("Denda        : Rp%.0f\n", denda[i])
			fmt.Printf("TOTAL BAYAR  : Rp%.0f\n", total[i])
			fmt.Println("===================================")
			fmt.Println("Transaksi berhasil disimpan!")

		case 2:
			fmt.Println("\n===================================")
			fmt.Println("        RIWAYAT TRANSAKSI")
			fmt.Println("===================================")

			if jumlahTransaksi == 0 {
				fmt.Println("Belum ada transaksi!")
			} else {
				for i := 0; i < jumlahTransaksi; i++ {
					fmt.Println("\nTransaksi ke-", i+1)
					fmt.Println("Nama       :", nama[i])
					fmt.Println("Kendaraan  :", namaKendaraan(jenis[i]))
					fmt.Println("Durasi     :", durasi[i], "hari")
					fmt.Printf("Biaya sewa : Rp%d\n", biayaSewa[i])
					fmt.Printf("Diskon     : Rp%.0f\n", diskon[i])
					fmt.Println("Terlambat  :", terlambat[i], "hari")
					fmt.Printf("Denda      : Rp%.0f\n", denda[i])
					fmt.Printf("Total      : Rp%.0f\n", total[i])
				}
				fmt.Println("\nJumlah transaksi:", jumlahTransaksi)
			}

		case 3:
			fmt.Println("\nTerima kasih telah menggunakan")
			fmt.Println("Aplikasi Penyewaan Kendaraan!")
			return

		default:
			fmt.Println("Menu tidak valid! Silakan pilih 1-3.")
		}
	}
}
