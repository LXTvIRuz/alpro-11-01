# <h1 align="center">Laporan Praktikum Modul 11 - Array</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

## Dasar Teori

### A. Array
Array adalah kumpulan data bertipe sama yang disimpan berurutan dan diakses dengan indeks. Di Go, ukuran array **tetap** dan ditentukan saat dideklarasikan, misalnya `[NMAX]float64`. Indeksnya dimulai dari 0 (The Go Authors, n.d.). Karena ukurannya tetap, program biasanya membuat array sebesar `NMAX` dan memakai variabel `n` untuk menandai berapa elemen yang benar-benar terisi.

### B. Array sebagai Parameter
Array yang dikirim ke subprogram akan disalin (*by value*). Jadi kalau subprogram perlu mengubah isi array (parameter `in/out`), array dikirim sebagai pointer, misalnya `*arrReal`, dan dipanggil dengan `&data`. Untuk subprogram yang hanya membaca, array bisa dikirim biasa. Isi elemen pada array lewat pointer tetap diakses seperti biasa, misalnya `A[i]`.

### C. Operasi Dasar pada Array
Beberapa operasi yang dipakai pada praktikum ini:
- **Penelusuran (traversal)**, yaitu mengunjungi setiap elemen dari indeks 0 sampai `n-1`, misalnya untuk menjumlahkan, mencetak, atau mencari nilai terbesar dan terkecil.
- **Membalik urutan**, yaitu menukar elemen pertama dengan terakhir, kedua dengan kedua dari belakang, dan seterusnya sampai bagian tengah.
- **Menghapus elemen**, yaitu menggeser elemen setelahnya satu langkah ke kiri, lalu mengurangi `n`.
- **Menyisipkan elemen**, yaitu menggeser elemen mulai posisi tujuan satu langkah ke kanan, mengisi posisi itu, lalu menambah `n`.

## Guided

### 1. curah.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}

```

#### Deskripsi
Program mengolah data curah hujan bulanan yang disimpan dalam array. Ada lima subprogram:
- `bacaData` membaca `n` data ke dalam array.
- `cetakData` menampilkan semua elemen dengan 1 angka di belakang koma, dipisah koma, dan diakhiri titik.
- `cariMaksMin` mencari indeks nilai terbesar dan terkecil. Pembandingnya memakai `>` dan `<` (bukan `>=` dan `<=`), sehingga kalau ada nilai yang sama, indeks pertama yang dipakai. Hasilnya dikirim lewat parameter `out`.
- `rataRata` (fungsi) menjumlahkan semua data lalu membaginya dengan `n`.
- `balikData` membalik urutan array tanpa array bantu, yaitu dengan menukar elemen dari ujung depan dan belakang sampai bertemu di tengah.

`bacaData` dan `balikData` mengubah isi array, jadi arraynya dikirim sebagai pointer. Posisi tertinggi dan terendah ditampilkan mulai dari 1, jadi indeksnya ditambah 1.

| Masukan | Keluaran |
|---|---|
| `3`, `120.5 85.0 200.3` | Tertinggi `200.3` (data ke-3), terendah `85.0` (data ke-2), rata-rata `135.27` |
| `5`, `300.0 45.5 180.0 90.0 300.0` | Tertinggi `300.0` (data ke-1), terendah `45.5` (data ke-2), rata-rata `183.10` |
| `6`, `55.0 210.5 30.0 175.0 210.5 95.0` | Tertinggi `210.5` (data ke-2), terendah `30.0` (data ke-3), rata-rata `129.33` |

## Unguided

### 1. perpustakaan.go

```go
package main

import "fmt"

const NMAX int = 100

type book struct {
	code, title string
	borrowed    int
	pages       int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	var code string

	*n = 0
	fmt.Scan(&code)
	for code != "SELESAI" && *n < NMAX {
		T[*n].code = code
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++
		fmt.Scan(&code)
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0
	for i < *n {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed ||
			(T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages) {
			idx = i
		}
	}
	return idx
}

func main() {
	var T books
	var n, x int

	bacaData(&T, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)

	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}
	cetakData(T, n)

	fmt.Println("Total peminjaman:", totalPinjam(T, n))
	fmt.Println("Buku paling sering dipinjam:")
	idx := idxFavorit(T, n)
	fmt.Println(T[idx].code, T[idx].title, T[idx].borrowed, T[idx].pages)
}

```

##### Output
![Screenshot Output Unguided](/praktikum/11-array/Unguided/image.png)

#### Deskripsi
Program merapikan data buku perpustakaan. Buku yang jumlah peminjamannya kurang dari batas X dihapus, lalu ditampilkan total peminjaman dan buku yang paling sering dipinjam dari sisa data. Subprogram yang dipakai:
- `bacaData` membaca data buku sampai kode `SELESAI`, lalu mengirim jumlah data lewat parameter `n` (pointer). Nilai X dibaca setelahnya di `main`.
- `cetakData` menampilkan data buku, satu buku per baris.
- `hapusBuku` menghapus semua buku dengan peminjaman kurang dari X. Setiap buku yang dihapus ditutup dengan menggeser elemen sesudahnya ke kiri, lalu `n` dikurangi. Urutan buku yang tersisa tidak berubah. Setelah menghapus, indeks yang sama harus dicek lagi karena ada buku baru yang bergeser ke posisi itu.
- `totalPinjam` menjumlahkan peminjaman seluruh buku yang tersisa.
- `idxFavorit` mencari buku dengan peminjaman terbanyak. Kalau ada yang sama, dipilih yang halamannya lebih sedikit.

Alurnya, data awal dicetak, buku dihapus, lalu data hasilnya dicetak. Kalau tidak ada buku tersisa, program menampilkan `Tidak ada buku tersisa` dan berhenti, tanpa menghitung total.

| Masukan | Keluaran |
|---|---|
| 4 buku, X = `20` | B04 terhapus, total `105`, favorit `B03 OnePiece 40 150` |
| 4 buku, X = `20` | K01 terhapus, total `80`, favorit `K04 Biologi 30 150` |
| 4 buku, X = `50` | `Tidak ada buku tersisa` |

## Kesimpulan
Dari praktikum ini dipelajari cara mengolah data dalam array: menelusuri untuk mencari nilai terbesar, terkecil, dan rata-rata, membalik urutan tanpa array bantu, serta menghapus elemen dengan menggeser isi array. Karena array di Go disalin saat dikirim ke subprogram, array yang perlu diubah harus dikirim sebagai pointer. Selain itu, perlu hati-hati saat menghapus elemen di dalam perulangan, supaya elemen yang bergeser tidak terlewat.
