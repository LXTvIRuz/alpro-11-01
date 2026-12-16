package main

import "fmt"

const NMAX int = 100

type student struct {
	nim, name string
	grade     float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	var i int
	for i = 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}
	return -1
}

func rataRata(T students, n int) float64 {
	var i int
	var total float64
	if n == 0 {
		return 0
	}
	for i = 0; i < n; i++ {
		total += T[i].grade
	}
	return total / float64(n)
}

func main() {
	var T students
	var s student
	var n, i int

	fmt.Scan(&s.nim)
	for s.nim != "STOP" {
		fmt.Scan(&s.name, &s.grade)
		if cariNIM(T, n, s.nim) == -1 && n < NMAX {
			T[n] = s
			n++
		}
		fmt.Scan(&s.nim)
	}

	for i = 0; i < n; i++ {
		fmt.Println(T[i].nim, T[i].name, T[i].grade)
	}
	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}
