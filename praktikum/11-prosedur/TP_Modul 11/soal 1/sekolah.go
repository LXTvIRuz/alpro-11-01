package main

import "fmt"

const NMAX int = 1001

type tabMurid [NMAX]string

func cariMurid(T tabMurid, n int, nama string, posisi *int, ketemu *bool) {
	var i int = 0
	*ketemu = false
	for i < n && !*ketemu {
		if T[i] == nama {
			*ketemu = true
			*posisi = i + 1
		}
		i++
	}
}

func hitungHuruf(T tabMurid, n int, h byte, jumlah *int) {
	var i int
	*jumlah = 0
	for i = 0; i < n; i++ {
		if T[i][0] == h {
			*jumlah++
		}
	}
}

func main() {
	var T tabMurid
	var n, i, posisi, jumlah int
	var nama string
	var ketemu bool

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&nama)

	cariMurid(T, n, nama, &posisi, &ketemu)
	hitungHuruf(T, n, nama[0], &jumlah)

	if ketemu {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", posisi)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}
	fmt.Printf("Jumlah murid dengan huruf awal %c: %d\n", nama[0], jumlah)
}
