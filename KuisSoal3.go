package main
import "fmt"
func tabungan(n int) int {
	if n == 1 {
		return 1
	}
	if n%2 == 0 {
		return 2*n + tabungan(n-1)
	}
	return n + tabungan(n-1)
}

func main() {
	n := 14
	fmt.Println("Jumlah hari:", n)
	fmt.Println("Total Tabungan:", tabungan(n))
}