# <h1 align="center">Tugas Pendahuluan Modul 12 - Searching</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	var i, idx int
	idx = 0
	for i = 1; i < n; i++ {
		if puluhan(A[i]) > puluhan(A[idx]) {
			idx = i
		} else if puluhan(A[i]) == puluhan(A[idx]) && A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	var i, idx int
	idx = 0
	for i = 1; i < n; i++ {
		if puluhan(A[i]) < puluhan(A[idx]) {
			idx = i
		} else if puluhan(A[i]) == puluhan(A[idx]) && A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Println("Digit puluhan terbesar:", A[idxPuluhanMax(A, n)])
	fmt.Println("Digit puluhan terkecil:", A[idxPuluhanMin(A, n)])
}

```

##### Output
![Screenshot Output Soal 1](/praktikum/12-searching/TP_MODUL13/Soal%201/image.png)

#### Deskripsi
Program mencari bilangan dengan digit puluhan (digit kedua dari kanan) terbesar dan terkecil dari sekumpulan bilangan bulat positif. Ada tiga fungsi:
- `puluhan` mengambil digit puluhan dari sebuah bilangan, yaitu dengan membagi 10 lalu mengambil sisa bagi 10. Misalnya `1923` menjadi `192`, lalu sisa bagi 10 adalah `2`. Bilangan satu digit punya digit puluhan 0.
- `idxPuluhanMax` mencari indeks bilangan dengan digit puluhan terbesar. Kalau digit puluhannya sama, dipilih bilangan yang nilainya lebih besar.
- `idxPuluhanMin` mencari indeks bilangan dengan digit puluhan terkecil. Kalau digit puluhannya sama, dipilih bilangan yang nilainya lebih kecil.

Pada kedua fungsi pencarian, elemen pertama dijadikan acuan awal. Setiap elemen berikutnya menggantikan acuan kalau digit puluhannya lebih unggul, atau sama tetapi nilainya lebih unggul. Keluarannya dua baris berisi bilangan hasil pemilihan.

| Masukan | Keluaran |
|---|---|
| `6`: 145 278 912 364 487 251 | Terbesar `487`, terkecil `912` |
| `8`: 1923 9102 7691 231 5021 765 696 9011 | Terbesar `7691`, terkecil `9102` |
| `5`: 9999 1076 10512 2450 1987 | Terbesar `9999`, terkecil `10512` |

### 2. lomba.go

```go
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

```

##### Output
![Screenshot Output Soal 2](/praktikum/12-searching/TP_MODUL13/soal%202/image.png)

#### Deskripsi
Program mengelola data peserta lomba coding (ID, nama, nilai, durasi) dan mencari tiga hal tanpa mengurutkan data. Ada tiga fungsi:
- `idxTerbaik` mencari peserta dengan nilai tertinggi. Kalau nilainya sama, dipilih yang durasinya lebih cepat (lebih kecil).
- `idxTerendah` mencari peserta dengan nilai terendah. Kalau nilainya sama, dipilih yang durasinya lebih lama (lebih besar).
- `diAtasRata` menghitung berapa peserta yang nilainya di atas rata-rata. Rata-rata dihitung dulu dari total nilai dibagi jumlah peserta, dengan konversi ke `float64`, lalu peserta dengan nilai lebih besar dari rata-rata dihitung.

Keluarannya data peserta terbaik, data peserta dengan nilai terendah, dan jumlah peserta di atas rata-rata.

| Masukan | Keluaran |
|---|---|
| `5` peserta (nilai 90, 85, 90, 70, 88) | Terbaik `A03 Raka 90 45`, terendah `A04 Dini 70 60`, di atas rata-rata `4` |
| `4` peserta (nilai 75, 95, 95, 60) | Terbaik `P03 Caca 95 65`, terendah `P04 Dodi 60 90`, di atas rata-rata `2` |
| `6` peserta (nilai 80, 82, 78, 82, 90, 75) | Terbaik `S05 Wati 90 70`, terendah `S06 Rina 75 50`, di atas rata-rata `3` |

## Kesimpulan
Dari tugas ini terlihat bahwa pencarian nilai ekstrem bisa punya aturan tambahan saat ada nilai yang sama, misalnya memilih berdasarkan nilai atau durasi. Aturan itu cukup ditulis di syarat perbandingannya, tanpa perlu mengurutkan data. Menyimpan indeks juga memudahkan karena seluruh data peserta bisa langsung diambil.