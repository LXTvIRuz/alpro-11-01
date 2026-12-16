package main

import "fmt"

func hitungluas(alas, tinggi int, luas *float64) {
	*luas = float64(alas*tinggi) / 2
}

func main() {
	var n, a, t int
	var hasil float64
	fmt.Scan(&n)
	for i := 1; i <= n; i++ {
		fmt.Scan(&a, &t)
		hitungluas(a, t, &hasil)
		fmt.Println(hasil)
	}
}
