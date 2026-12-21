package main

import "fmt"

func main() {
	var jenis, hari, karcis string
	var durasi, i int
	var total float64
	var denda bool

	fmt.Print("Masukkan jenis kendaraan (mobil/motor): ")
	fmt.Scan(&jenis)

	if jenis == "mobil" {
		fmt.Print("Masukkan durasi parkir (jam): ")
		fmt.Scan(&durasi)

		if durasi <= 0 {
			fmt.Println("Error: durasi harus lebih dari 0 jam.")
		} else {
			total = 5000
			for i = 2; i <= durasi; i++ {
				total = total + 3000
			}

			fmt.Print("Masukkan hari (weekday/weekend): ")
			fmt.Scan(&hari)

			if hari == "weekend" {
				total = total + (total * 0.2)
			} else if hari != "weekday" {
				fmt.Println("Error: input hari tidak valid.")
			}

			if hari == "weekday" || hari == "weekend" {
				fmt.Print("Apakah karcis hilang? (y/n): ")
				fmt.Scan(&karcis)

				if karcis == "y" {
					denda = true
					total = total + 20000
				} else if karcis == "n" {
					denda = false
				} else {
					fmt.Println("Error: input karcis tidak valid.")
				}

				if karcis == "y" || karcis == "n" {
					fmt.Printf("Total biaya parkir mobil: Rp %.0f\n", total)
					if denda {
						fmt.Println("(Termasuk denda karcis hilang Rp 20000)")
					}
				}
			}
		}

	} else if jenis == "motor" {
		fmt.Print("Masukkan durasi parkir (jam): ")
		fmt.Scan(&durasi)

		if durasi <= 0 {
			fmt.Println("Error: durasi harus lebih dari 0 jam.")
		} else {
			total = 2000
			for i = 2; i <= durasi; i++ {
				total = total + 1000
			}

			fmt.Print("Masukkan hari (weekday/weekend): ")
			fmt.Scan(&hari)

			if hari == "weekend" {
				total = total + (total * 0.2)
			} else if hari != "weekday" {
				fmt.Println("Error: input hari tidak valid.")
			}

			if hari == "weekday" || hari == "weekend" {
				fmt.Print("Apakah karcis hilang? (y/n): ")
				fmt.Scan(&karcis)

				if karcis == "y" {
					denda = true
					total = total + 20000
				} else if karcis == "n" {
					denda = false
				} else {
					fmt.Println("Error: input karcis tidak valid.")
				}

				if karcis == "y" || karcis == "n" {
					fmt.Printf("Total biaya parkir motor: Rp %.0f\n", total)
					if denda {
						fmt.Println("(Termasuk denda karcis hilang Rp 20000)")
					}
				}
			}
		}

	} else {
		fmt.Println("Error: jenis kendaraan tidak valid.")
	}
}
