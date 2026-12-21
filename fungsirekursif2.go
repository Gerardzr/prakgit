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