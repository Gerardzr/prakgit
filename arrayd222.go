package main

import "fmt"

func main() {
	    m:= [2][3]int{{1, 2, 3}, {3, 4, 5}}

		
	
	total := 0
	for i := 0; i < len(m); i++ {
		for j := 0; j < len(m[i]); j++ {
			total += m[i][j]
		}
		fmt.Println(total)
	}
