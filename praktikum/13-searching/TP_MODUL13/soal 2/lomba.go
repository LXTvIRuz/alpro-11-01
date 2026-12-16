package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	var i, idx int
	idx = 0
	for i = 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai {
			idx = i
		} else if T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi {
			idx = i
		}
	}
	return idx
}

// idxTerendah: nilai terendah; jika sama, durasi paling lama
func idxTerendah(T TabPeserta, n int) int {
	var i, idx int
	idx = 0
	for i = 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai {
			idx = i
		} else if T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	var i, total, jumlah int
	total = 0
	for i = 0; i < n; i++ {
		total = total + T[i].nilai
	}
	jumlah = 0
	for i = 0; i < n; i++ {
		if T[i].nilai*n > total {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var T TabPeserta
	var n, i, b, r int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	b = idxTerbaik(T, n)
	r = idxTerendah(T, n)

	fmt.Println("Peserta terbaik:", T[b].id, T[b].nama, T[b].nilai, T[b].durasi)
	fmt.Println("Peserta dengan nilai terendah:", T[r].id, T[r].nama, T[r].nilai, T[r].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRata(T, n))
}
