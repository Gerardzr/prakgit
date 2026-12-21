package main

import "fmt"

func hitungDigit(n int) int {
	if n < 10 {
		return 1
	}
		return 1 + hitungDigit(n/10)
}

func main() {
	fmt.Println(hitungDigit(42630029)) 
}
