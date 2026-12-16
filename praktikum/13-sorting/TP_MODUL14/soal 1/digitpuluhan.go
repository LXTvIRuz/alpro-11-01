package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func lebihAwal(a, b int) bool {
	if puluhan(a) != puluhan(b) {
		return puluhan(a) < puluhan(b)
	}
	return a < b
}

func insertionSortPuluhan(A *arrInt, n int) {
	var i, j, key int
	for i = 1; i < n; i++ {
		key = A[i]
		j = i - 1
		for j >= 0 && lebihAwal(key, A[j]) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = key
	}
}

func cariPuluhan(A arrInt, n, d int) {
	var i int
	var ada bool = false

	fmt.Printf("Bilangan dengan digit puluhan %d:", d)
	for i = 0; i < n; i++ {
		if puluhan(A[i]) == d {
			fmt.Printf(" %d", A[i])
			ada = true
		}
	}
	if !ada {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting:")
	for i = 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()

	cariPuluhan(A, n, d)
}
