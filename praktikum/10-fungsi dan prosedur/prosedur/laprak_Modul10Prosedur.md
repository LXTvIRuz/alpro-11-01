# <h1 align="center">Laporan Praktikum Modul 10 - Prosedur</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

## Dasar Teori

### A. Prosedur
Prosedur adalah subprogram yang menjalankan suatu tugas tanpa mengembalikan nilai lewat `return`. Di Go, prosedur ditulis sebagai `func` tanpa tipe kembalian. Hasilnya tidak dikembalikan, melainkan disimpan ke parameter yang dikirim dari program pemanggil. Dengan prosedur, program bisa dipecah menjadi bagian-bagian kecil yang punya satu tugas, seperti membaca data, memproses, dan mencetak.

### B. Parameter in, out, dan in/out
Ada tiga jenis parameter pada prosedur:
- **in**: nilai hanya dibaca. Dikirim biasa.
- **out**: parameter dipakai untuk menyimpan hasil.
- **in/out**: nilai awalnya dipakai, lalu diubah oleh prosedur.

Go mengirim parameter sebagai salinan (*by value*), sehingga perubahan di dalam prosedur tidak terlihat dari luar (The Go Authors, n.d.). Agar perubahannya terlihat, parameter `out` dan `in/out` dikirim sebagai **pointer** (`*tipe`) dan dipanggil dengan alamat variabelnya (`&variabel`). Di dalam prosedur, isi variabelnya diakses lewat `*`.

### C. Array sebagai Parameter
Array di Go juga disalin saat dikirim ke fungsi. Jadi untuk prosedur yang mengubah isi array, array dikirim sebagai pointer ke array. Untuk array yang hanya dibaca, cukup dikirim biasa. Karena ukurannya tetap `NMAX`, banyaknya data yang sebenarnya dipakai dikirim lewat parameter `n`.

## Guided

### 1. sapi.go

```go
package main

import "fmt"

const NMAX = 10000

type Arr [NMAX]int

func mengisiSapi(T *Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func geserKanan(T *Arr, n int) {
	var temp int = T[n-1]

	for i := n - 1; i > 0; i-- {
		T[i] = T[i-1]
	}

	T[0] = temp
}

func cetak(T Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(T[i], " ")
	}
	fmt.Println()
}

func main() {
	var n, k int
	fmt.Scan(&n, &k)

	var T Arr
	mengisiSapi(&T, n)

	k = k % n

	for i := 0; i < k; i++ {
		geserKanan(&T, n)
	}

	cetak(T, n)

}

```

#### Deskripsi
Program menentukan susunan sapi setelah K hari, dengan aturan sapi di kandang terakhir pindah ke kandang pertama dan sapi lain bergeser satu kandang ke kanan. Ada tiga prosedur:
- `bacaData` membaca `n` nomor sapi ke dalam array.
- `geserKanan` menggeser isi array satu langkah ke kanan. Sapi terakhir disimpan dulu, elemen lain digeser dari belakang ke depan, lalu sapi yang disimpan tadi ditaruh di kandang pertama.
- `cetak` menampilkan isi array dalam satu baris, dipisah spasi.

`bacaData` dan `geserKanan` mengubah isi array, jadi array dikirim sebagai pointer.

Karena K bisa sampai satu miliar, `geserKanan` tidak dipanggil K kali. Setelah N hari, susunan kembali seperti semula, sehingga yang perlu dijalankan hanya **K mod N** kali.

| Masukan | Keluaran |
|---|---|
| `5 2`, `1 2 4 8 9` | `8 9 1 2 4` |
| `5 1000000000`, `10 20 30 40 50` | `10 20 30 40 50` |
| `4 6`, `7 3 5 1` | `5 1 7 3` |

## Unguided

### 1. nim.go

```go
package main

import "fmt"

const NMAX int = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n, x int, idx *int) {
	*idx = -1
	i := 0
	for i < n && *idx == -1 {
		if T[i] == x {
			*idx = i
		}
		i++
	}
}

func ubahNIM(T *tabNIM, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var T tabNIM
	var n, x, idx, baru int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&x)

	cariNIM(T, n, x, &idx)

	if idx != -1 {
		fmt.Scan(&baru)
		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", x, idx+1)
		ubahNIM(&T, idx, baru)
		fmt.Println("Daftar NIM setelah terjadi perubahan data:")
		cetak(T, n)
	} else {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	}
}

```

#### Deskripsi
Program mencari NIM mahasiswa dan menggantinya dengan NIM baru kalau ketemu. Ada tiga prosedur:
- `cariNIM` mencari NIM `x` di array. Hasilnya dikirim lewat parameter `idx` (pointer): berisi indeks NIM kalau ketemu, atau `-1` kalau tidak.
- `ubahNIM` mengganti isi `T[idx]` dengan NIM baru. Array dikirim sebagai pointer supaya perubahannya terlihat di `main`.
- `cetak` menampilkan semua NIM, satu per baris.

Alurnya, `main` membaca data lalu memanggil `cariNIM`. Kalau `idx` bukan `-1`, program membaca NIM pengganti, memanggil `ubahNIM`, lalu mencetak posisi (indeks + 1) dan daftar NIM terbaru. Kalau `-1`, cukup tampil `NIM tidak ditemukan dalam sistem`, dan NIM pengganti tidak dibaca.

Posisi ditampilkan dimulai dari 1, sedangkan indeks array dari 0. NIM berisi 12 digit, jadi tipe datanya harus cukup besar (`int` pada Go 64-bit sudah cukup).

| Masukan | Keluaran |
|---|---|
| 5 NIM, dicari `103012400790`, pengganti `1301223049` | Terdaftar di posisi ke-4, NIM tersebut berubah menjadi `1301223049` |
| 3 NIM, dicari `103012400999` | `NIM tidak ditemukan dalam sistem` |

## Kesimpulan
Dari praktikum ini dipelajari bahwa prosedur dipakai untuk tugas yang hasilnya tidak berupa satu nilai kembalian, seperti membaca data, menggeser isi array, atau mengubah data. Agar hasilnya terlihat di program utama, parameter `out` dan `in/out` perlu dikirim sebagai pointer. Selain itu, memikirkan cara yang lebih efisien juga penting, seperti memakai `K mod N` pada `sapi.go` supaya prosedur tidak dipanggil miliaran kali.
