package main

import "fmt"

func minimum(T []int) int {
	min := T[0]
	for _, v := range T[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

func main() {
	data := []int{5, 3, 8, 1, 4}
	if len(data) >= 1 {
		fmt.Println("Minimum:", minimum(data)) // Minimum: 1
	} else {
		fmt.Println("Array kosong")
	}
}
