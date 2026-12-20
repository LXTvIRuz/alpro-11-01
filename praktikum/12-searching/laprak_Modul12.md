# <h1 align="center">Laporan Praktikum Modul 12 - Searching</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

## Dasar Teori

### A. Mencari Nilai Terkecil dan Terbesar
Mencari nilai ekstrem pada array dilakukan dengan menelusuri seluruh elemen dan membandingkannya satu per satu. Caranya, elemen pertama dianggap sebagai nilai terkecil (atau terbesar) sementara. Setiap elemen berikutnya dibandingkan, dan kalau ada yang lebih kecil (atau lebih besar), nilai sementara diganti. Setelah semua elemen diperiksa, yang tersisa adalah nilai ekstrem sebenarnya. Cara ini tidak perlu mengurutkan array.

### B. Menyimpan Indeks, Bukan Hanya Nilai
Lebih baik menyimpan **indeks** elemen ekstrem daripada nilainya saja. Dengan indeks, nilainya tetap bisa diambil lewat `A[idx]`, dan data lain pada elemen yang sama juga bisa diakses, misalnya nama atau durasi. Kalau ada beberapa nilai yang sama, memakai pembanding `<` atau `>` (bukan `<=` atau `>=`) membuat indeks pertama tetap dipilih.

### C. Pencarian Ekstrem dengan Syarat
Kalau pencarian hanya berlaku untuk elemen yang memenuhi syarat tertentu (misalnya hanya nomor kursi ganjil), bisa jadi tidak ada elemen yang memenuhinya. Karena itu, indeks diberi nilai awal `-1` sebagai penanda belum ada. Elemen pertama yang memenuhi syarat langsung dijadikan acuan, dan elemen berikutnya dibandingkan dengannya.

### D. Nilai Terkecil Kedua dan Terbesar Kedua
Nilai terkecil kedua adalah nilai terkecil di antara elemen yang **lebih besar dari** nilai terkecil. Nilai terbesar kedua adalah nilai terbesar di antara elemen yang **lebih kecil dari** nilai terbesar. Karena bisa jadi tidak ada nilai seperti itu (misalnya semua elemen sama), hasilnya perlu disertai penanda `ada` yang bernilai `true` atau `false`.

## Guided

### 1. minmax.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}

```

#### Deskripsi
Program mencari nilai terkecil, terbesar, terkecil kedua, dan terbesar kedua dari N bilangan bulat dalam array, tanpa mengurutkannya. Ada enam subprogram:
- `inputData` membaca `n` bilangan ke dalam array.
- `printData` menampilkan isi array dalam satu baris, dipisah spasi.
- `idxMin` dan `idxMax` (fungsi) mengembalikan indeks nilai terkecil dan terbesar. Pembandingnya memakai `<` dan `>`, jadi kalau ada nilai yang sama, indeks pertama yang dipilih.
- `keduaTerkecil` mencari nilai terkecil yang lebih besar dari `min`. Setiap elemen yang lebih besar dari `min` dibandingkan dengan kandidat sebelumnya, dan yang paling kecil dipertahankan. Kalau belum ada kandidat, elemen pertama yang memenuhi langsung dijadikan kandidat dan `ada` menjadi `true`.
- `keduaTerbesar` bekerja serupa, tetapi mencari nilai terbesar yang lebih kecil dari `maks`.

Hasil `ada` dan `nilai` dikirim lewat parameter `out` (pointer). Kalau `ada` bernilai `false`, program menampilkan `tidak ada`. Indeks yang ditampilkan dimulai dari 0.

| Masukan | Keluaran |
|---|---|
| `5`, `31 4 53 45 10` | Terkecil `4` (indeks 1), terbesar `53` (indeks 2), kedua `10` dan `45` |
| `10`, `1 10 2 9 3 8 4 7 5 6` | Terkecil `1` (indeks 0), terbesar `10` (indeks 1), kedua `2` dan `9` |
| `7`, `111 222 333 44 55 6 7` | Terkecil `6` (indeks 5), terbesar `333` (indeks 2), kedua `7` dan `222` |
| `4`, `8 8 8 8` | Terkecil dan terbesar `8` (indeks 0), kedua `tidak ada` |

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

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	ganjil := idxGanjilMin(T, n)
	if ganjil != -1 {
		cetakPenonton(T[ganjil])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	genap := idxGenapMax(T, n)
	if genap != -1 {
		cetakPenonton(T[genap])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}

```

##### Output
![Screenshot Output Unguided](/praktikum/12-searching/Unguided/image.png)

#### Deskripsi
Program mencari dua penonton yang dipanggil masuk lebih dulu: penonton kursi ganjil dengan nomor terkecil dan penonton kursi genap dengan nomor terbesar. Data penonton (ID, nama, nomor kursi) disimpan dalam array bertipe bentukan. Subprogram yang dipakai:
- `idxGanjilMin` mengembalikan indeks penonton kursi ganjil dengan nomor terkecil. Indeks awalnya `-1`. Setiap penonton berkursi ganjil dibandingkan: kalau indeks masih `-1` atau nomor kursinya lebih kecil, indeks diganti. Kalau tidak ada kursi ganjil, hasilnya tetap `-1`.
- `idxGenapMax` bekerja serupa untuk kursi genap, dengan nomor terbesar.
- `cetakPenonton` menampilkan data satu penonton dengan format `ID: ... | Nama: ... | Kursi: ...`.

Kursi ganjil dikenali dari sisa bagi 2 yang bukan 0, dan genap dari sisa bagi 2 yang sama dengan 0. Di `main`, kedua judul bagian tetap ditampilkan. Kalau hasilnya `-1`, program menampilkan `Tidak ada penonton kursi ganjil` atau `Tidak ada penonton kursi genap`, dan kalau tidak, data penontonnya dicetak.

| Masukan | Keluaran |
|---|---|
| `5` penonton (kursi 7, 2, 9, 4, 1) | Ganjil terkecil: Euis (kursi 1), genap terbesar: Dodi (kursi 4) |
| `4` penonton (kursi 2, 10, 6, 8) | `Tidak ada penonton kursi ganjil`, genap terbesar: Sinta (kursi 10) |
| `3` penonton (kursi 5, 1, 3) | Ganjil terkecil: Bima (kursi 1), `Tidak ada penonton kursi genap` |

## Kesimpulan
Dari praktikum ini dipelajari cara mencari nilai terkecil, terbesar, dan nilai kedua pada array tanpa mengurutkannya, cukup dengan satu kali penelusuran. Menyimpan indeks membuat data lain pada elemen yang sama tetap bisa diambil. Penanda `-1` atau `ada` dipakai untuk kasus ketika tidak ada elemen yang memenuhi syarat, supaya program tidak salah menampilkan hasil.
