# <h1 align="center">Laporan Praktikum Modul 13 - Searching dan Sorting</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

## Dasar Teori

### A. Searching (Pencarian)
Searching adalah proses mencari sebuah nilai di dalam kumpulan data. Ada dua cara yang dipakai pada modul ini:
- **Sequential search** memeriksa elemen satu per satu dari awal sampai nilai ditemukan atau data habis. Cara ini bisa dipakai pada data yang belum terurut.
- **Binary search** hanya bisa dipakai pada data yang **sudah terurut**. Nilai tengah dibandingkan dengan nilai yang dicari. Kalau nilai yang dicari lebih besar, pencarian dilanjutkan di bagian kanan, kalau lebih kecil di bagian kiri. Setiap langkah membuang separuh data, jadi jauh lebih cepat untuk data yang banyak.

### B. Sorting (Pengurutan)
Sorting adalah proses menyusun data berdasarkan urutan tertentu, misalnya dari kecil ke besar (ascending).
- **Selection sort** mencari elemen terkecil dari bagian yang belum terurut, lalu menukarnya ke posisi paling depan bagian itu. Langkah ini diulang sampai semua elemen terurut.
- **Insertion sort** mengambil elemen satu per satu, lalu menyisipkannya ke posisi yang tepat pada bagian yang sudah terurut. Caranya dengan menggeser elemen yang lebih besar satu langkah ke kanan.

### C. Mengurutkan Data Bertipe Bentukan
Kalau yang diurutkan adalah data bertipe bentukan (misalnya penonton), pembandingnya memakai salah satu field, seperti nomor kursi. Saat dua elemen ditukar, seluruh datanya ikut berpindah, bukan hanya field yang dibandingkan.

## Guided

### 1. urutcari.go

```go
package main

import "fmt"

// Deklarasi konstanta dan tipe bentukan array statis sesuai spesifikasi soal
const MAX int = 9999

type arrInt [MAX]int

func main() {
	var data arrInt
	var n, q, cari, indeks, langkah int

	// 1. Membaca banyaknya data (N) dan mengisi elemen array
	fmt.Scan(&n)
	inputData(&data, n)

	// 2. Mengurutkan array secara ascending menggunakan Insertion Sort
	insertionSortAsc(&data, n)

	// 3. Menampilkan hasil array yang sudah terurut
	printData(data, n)

	// 4. Membaca banyaknya pencarian (Q) dan melakukan Binary Search untuk tiap angka
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		indeks = binarySearch(data, n, cari, &langkah)

		if indeks != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
		}
	}
}

// Procedure untuk membaca n buah bilangan bulat ke dalam array A
// Parameter A menggunakan pointer (*arrInt) karena bersifat in/out
func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure untuk menampilkan isi array A[0..n-1]
// Parameter A tanpa pointer karena hanya dibaca (in)
func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

// Procedure untuk mengurutkan array A[0..n-1] secara menaik (ascending)
func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	// Mulai dari indeks ke-1 karena elemen indeks ke-0 dianggap sudah terurut
	for pass = 1; pass < n; pass++ {
		temp = A[pass] // Simpan nilai yang akan disisipkan
		i = pass

		// Geser elemen-elemen sebelumnya yang lebih besar dari temp ke kanan
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}

		// Tempatkan temp pada posisi yang tepat
		A[i] = temp
	}
}

// Function untuk mencari nilai x pada array A yang sudah terurut menaik
// Mengembalikan indeks ditemukan atau -1 jika tidak ada, serta menghitung jumlah langkah
func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0 // Inisialisasi jumlah langkah pencarian

	// Pencarian berlanjut selama batas kiri <= kanan dan data belum ditemukan
	for kiri <= kanan && ketemu == -1 {
		*langkah++ // Tambah 1 langkah setiap menghitung dan membandingkan nilai tengah
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah // Data ditemukan pada indeks tengah
		} else if A[tengah] < x {
			kiri = tengah + 1 // Cari di bagian kanan
		} else {
			kanan = tengah - 1 // Cari di bagian kiri
		}
	}

	return ketemu
}

```

#### Deskripsi
Program mengurutkan N bilangan bulat secara ascending dengan insertion sort, lalu mencari sejumlah bilangan dengan binary search. Subprogram yang dipakai:
- `inputData` membaca `n` bilangan ke dalam array, dan `printData` menampilkannya dalam satu baris.
- `insertionSortAsc` mengambil elemen mulai dari indeks 1. Elemen itu disimpan dulu, lalu elemen sebelumnya yang lebih besar digeser satu langkah ke kanan, sampai ketemu tempat yang pas untuk elemen yang disimpan.
- `binarySearch` memakai batas `kiri = 0` dan `kanan = n-1`. Setiap putaran, `tengah` dihitung dan dibandingkan dengan nilai yang dicari, dan satu langkah dicatat. Kalau sama, indeks dikembalikan. Kalau nilai tengah lebih kecil, `kiri` dinaikkan ke `tengah+1`. Kalau lebih besar, `kanan` diturunkan ke `tengah-1`. Pencarian berhenti kalau ketemu atau `kiri > kanan`, dan hasilnya `-1`. Jumlah langkah dikirim lewat parameter `langkah` (pointer).

Setiap pencarian menampilkan indeks (kalau ketemu) atau pesan tidak ditemukan, disertai jumlah langkahnya.

| Masukan | Keluaran |
|---|---|
| `5`: 31 4 53 45 10, cari `45` dan `7` | Terurut `4 10 31 45 53`, `45` di indeks 3 (2 langkah), `7` tidak ditemukan (3 langkah) |
| `10`: 1 10 2 9 3 8 4 7 5 6, cari `1`, `10`, `11` | `1` di indeks 0 (3 langkah), `10` di indeks 9 (4 langkah), `11` tidak ditemukan (4 langkah) |
| `7`: 111 222 333 44 55 6 7, cari `55` dan `100` | `55` di indeks 3 (1 langkah), `100` tidak ditemukan (3 langkah) |

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idxMin].NomorKursi {
				idxMin = j
			}
		}
		T[i], T[idxMin] = T[idxMin], T[i]
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var T arrPenonton
	var n, q, k int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Scan(&q)
	fmt.Println("=== HASIL PENCARIAN ===")
	for i := 0; i < q; i++ {
		fmt.Scan(&k)
		idx := cariKursi(T, n, k)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}

```

##### Output
![Screenshot Output Unguided](/praktikum/13-sorting/Unguided/image.png)

#### Deskripsi
Program membantu petugas konser mengecek apakah sebuah kursi sudah ditempati. Data penonton (ID, nama, nomor kursi) diurutkan berdasarkan nomor kursi, lalu pertanyaan dijawab dengan binary search. Ada dua subprogram:
- `selectionSortKursi` mengurutkan array secara ascending berdasarkan `NomorKursi`. Untuk setiap posisi `i`, dicari indeks kursi terkecil dari `i` sampai `n-1`, lalu elemen di sana ditukar dengan elemen di posisi `i`.
- `cariKursi` melakukan binary search berdasarkan nomor kursi. Fungsi ini mengembalikan indeks penonton yang menempati kursi `k`, atau `-1` kalau kursi kosong.

Alurnya, program membaca data, mengurutkannya, lalu mencetak daftar penonton terurut dengan format `Kursi X: Nama (ID Y)`. Setelah itu program membaca Q nomor kursi. Untuk tiap nomor, program menampilkan `Kursi X ditempati Nama` kalau ketemu, atau `Kursi X kosong` kalau tidak.

| Masukan | Keluaran |
|---|---|
| 5 penonton, cari kursi `4`, `5`, `9` | Kursi 4 ditempati Dodi, kursi 5 kosong, kursi 9 ditempati Caca |
| 4 penonton, cari kursi `1` dan `8` | Kursi 1 kosong, kursi 8 ditempati Fajar |

## Kesimpulan
Dari praktikum ini dipelajari bahwa pencarian dengan binary search jauh lebih cepat daripada memeriksa satu per satu, tetapi syaratnya data harus sudah terurut. Karena itu, pengurutan (insertion sort atau selection sort) dilakukan lebih dulu. Pada data bertipe bentukan, pengurutan dan pencarian berpatokan pada satu field, sedangkan saat bertukar posisi seluruh datanya ikut berpindah.
