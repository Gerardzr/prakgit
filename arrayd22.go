package main

import "fmt"

func main() {
    m:= [2][3]int{
        {10, 20, 30},
        {40, 50, 60},
    }

    fmt.Println(m)

	for i := 0; i < len(m); i++{
		for j := 0; j < len(m[i]); j++ {
			fmt.Printf("%d ", m[i][j])

		}
		fmt.Println()
	}

}