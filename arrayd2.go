package main

import "fmt"

func main() {
    matriks := [2][3]int{
        {1, 2, 3},
        {4, 5, 6},
    }

    fmt.Println(matriks[0][2]) 
    matriks[1][0] = 40

    for i, baris := range matriks {
        for j, nilai := range baris {
            fmt.Printf("matriks[%d][%d] = %d\n", i, j, nilai)
        }
    }
}