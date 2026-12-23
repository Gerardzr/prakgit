package main

import "fmt"

const TARIF_PER_KG = 9500
const BIAYA_ANTAR = 3000

func main() {

	fmt.Println("Nama: Johanes Viandry Gerard Kefi | NIM: 42630029")
	fmt.Println("GERARD LAUNDRY")
	fmt.Println("KHUSUS PELAJAR UNDIKNAS")
	var berat float64
	var uang int

	fmt.Print("Berat cucian (kg): ")
	fmt.Scan(&berat)
		if berat > 20 {
		fmt.Println("Melebihi kapasitas, maksimalnya 20 kg per cucian ya.")
		return
	}
	fmt.Print("Uang yang diterima (Rp): ")
	fmt.Scan(&uang)
	biayaCuci := int(berat*TARIF_PER_KG + 0.5)
	total := biayaCuci + BIAYA_ANTAR
	totalBayar := (total + 99) / 100 * 100
	kembalian := uang - totalBayar
		if uang < totalBayar {
		fmt.Printf("Uang kurang Rp%d\n", totalBayar-uang)
		return
	}

	fmt.Printf("Berat cucian  : %.2f kg\n", berat)
	fmt.Printf("Tarif per kg  : Rp%d\n", TARIF_PER_KG)
	fmt.Printf("Biaya cuci    : Rp%d\n", biayaCuci)
	fmt.Printf("Biaya antar   : Rp%d\n", BIAYA_ANTAR)
	fmt.Printf("Total         : Rp%d\n", total)
	fmt.Printf("Total bayar   : Rp%d\n", totalBayar)
	fmt.Printf("Uang diterima : Rp%d\n", uang)
	fmt.Printf("Kembalian     : Rp%d\n", kembalian)

	fmt.Println("Terima kasih sudah mencuci di GERARD LAUNDRY")
}



package main

import "fmt"

func jumlah(n int) int {

	if n == 0 {
		return 0
	}
	return n + jumlah(n-1)
}
func main (){
	fmt.Println(jumlah(6))
}