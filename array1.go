package main

import "fmt"

func main() {
	var nilai [4] int
	nilai[0] = 88
	nilai[1] = 76

	suhu := [3]float64{24.5,25,23.8}
	hari := [...]string{"SEN", "SEL", "RAB"}
    fmt.Println(nilai)
	fmt.Println(suhu)
	fmt.Println(len(hari))

nilai := []int{70,85,90,65,88}

for i := 0; i < len(nilai); i++ {
	fmt.Println(i, nilai[i])
}

for i v := range nilai {
	fmt.Println(i, v)
}

for_, v := range nilai {
	fmt.Println(v)
}
}



pulang, when yh pulang 
when yh
when yh pulang
when yh pulang