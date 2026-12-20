# <h1 align="center">Tugas Pendahuluan Modul 13 - Searching dan Sorting</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

### 1. digitpuluhan.go

```go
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

```

##### Output
![Screenshot Output Soal 1](/praktikum/13-sorting/TP_MODUL14/soal%201/image.png)

#### Deskripsi
Program mengurutkan bilangan berdasarkan digit puluhannya dengan insertion sort yang dimodifikasi, lalu mencari semua bilangan dengan digit puluhan tertentu. Ada tiga subprogram:
- `puluhan` mengambil digit kedua dari kanan, yaitu dengan membagi 10 lalu mengambil sisa bagi 10.
- `insertionSortPuluhan` bekerja seperti insertion sort biasa, hanya syarat penggeserannya diubah. Elemen yang disimpan digeser mundur selama elemen sebelumnya punya digit puluhan lebih besar, atau digit puluhannya sama tetapi nilainya lebih besar. Hasilnya urut ascending berdasarkan digit puluhan, dan kalau sama, berdasarkan nilai.
- `cariPuluhan` memakai sequential search. Seluruh elemen diperiksa dari awal sampai akhir, dan setiap bilangan dengan digit puluhan `d` dicetak dalam satu baris. Pencarian tidak berhenti di temuan pertama karena yang diminta semua bilangan. Kalau tidak ada satu pun, program mencetak `tidak ada`.

Keluarannya dua baris: data setelah diurutkan dan daftar bilangan dengan digit puluhan D.

| Masukan | Keluaran |
|---|---|
| `6`: 145 278 912 364 487 251, D = `4` | Terurut `912 145 251 364 278 487`, hasil `145` |
| `8`: 1923 9102 7691 231 5021 765 696 9011, D = `2` | Terurut `9102 9011 1923 5021 231 765 696 7691`, hasil `1923 5021` |
| `5`: 9999 1076 10512 2450 1987, D = `3` | Terurut `10512 2450 1076 1987 9999`, hasil `tidak ada` |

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

func lebihBaik(a, b Peserta) bool {
	if a.nilai != b.nilai {
		return a.nilai > b.nilai
	}
	return a.durasi < b.durasi
}

func selectionSortPeserta(T *TabPeserta, n int) {
	var i, j, idx int
	var temp Peserta

	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if lebihBaik(T[j], T[idx]) {
				idx = j
			}
		}
		temp = T[i]
		T[i] = T[idx]
		T[idx] = temp
	}
}

func cariID(T TabPeserta, n int, id string) int {
	var i int = 0
	var hasil int = -1

	for i < n && hasil == -1 {
		if T[i].id == id {
			hasil = i
		}
		i++
	}
	return hasil
}

func main() {
	var T TabPeserta
	var n, i, idx int
	var cari string

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&cari)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i = 0; i < n; i++ {
		fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx = cariID(T, n, cari)
	if idx != -1 {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", cari)
	}
}

```

##### Output
![Screenshot Output Soal 2](/praktikum/13-sorting/TP_MODUL14/soal%202/lomba.go)

#### Deskripsi
Program mengurutkan peserta lomba dengan selection sort, lalu mencari peringkat seorang peserta berdasarkan ID. Ada dua subprogram:
- `selectionSortPeserta` mengurutkan array secara descending berdasarkan nilai. Untuk tiap posisi `i`, dicari peserta terbaik dari `i` sampai `n-1`, lalu ditukar ke posisi `i`. Peserta dianggap lebih baik kalau nilainya lebih tinggi, atau nilainya sama tetapi durasinya lebih cepat (lebih kecil).
- `cariID` memakai sequential search untuk mencari ID dan mengembalikan indeksnya, atau `-1` kalau tidak ada.

Karena data sudah terurut, peringkat peserta sama dengan indeksnya ditambah 1. Keluarannya berisi seluruh data peserta terurut, lalu peringkat peserta yang dicari atau pesan bahwa ID tidak ditemukan.

| Masukan | Keluaran |
|---|---|
| `5` peserta, cari `A05` | Urutan A03, A01, A05, A02, A04; `A05 (Fajar)` peringkat ke-3 |
| `4` peserta, cari `P02` | Urutan P03, P02, P01, P04; `P02 (Beni)` peringkat ke-2 |
| `6` peserta, cari `S99` | Urutan S05, S02, S04, S01, S03, S06; `ID S99 tidak ditemukan` |

## Kesimpulan
Lewat tugas ini terlihat bahwa algoritma sorting bisa disesuaikan dengan aturan pengurutan sendiri, cukup dengan mengubah syarat perbandingannya, termasuk aturan tambahan saat ada nilai yang sama. Setelah data terurut, sequential search tetap bisa dipakai untuk mencari semua kemunculan sebuah nilai atau mencari posisi sebuah data, misalnya untuk menentukan peringkat.