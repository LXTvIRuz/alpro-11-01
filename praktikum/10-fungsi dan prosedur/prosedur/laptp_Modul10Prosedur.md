# <h1 align="center">Tugas Pendahuluan Modul 10 - Prosedur</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

### 1. sekolah.go

```go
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

```

##### Output
![Screenshot Output Soal 1](/praktikum/10-fungsi%20dan%20prosedur/prosedur/TP_Modul%2011/soal%201/image.png)

#### Deskripsi
Program mencari seorang murid di daftar absen, sekaligus menghitung berapa murid yang namanya berawalan huruf sama dengan nama yang dicari. Ada dua prosedur:
- `cariMurid` mencari nama di array. Hasilnya dikirim lewat dua parameter `out` (pointer): `ketemu` (`true` atau `false`) dan `posisi` (urutan absen, mulai dari 1, jadi indeks ditambah 1). Pencarian berhenti di nama pertama yang cocok.
- `hitungHuruf` menghitung berapa nama di array yang huruf pertamanya sama dengan `h`, lalu mengirim hasilnya lewat parameter `jumlah` (pointer).

Huruf `h` diambil dari karakter pertama nama yang dicari. Jadi baris kedua keluaran tetap muncul walaupun nama tidak ditemukan, seperti pada contoh 2 dengan hasil `0`. Keluaran terdiri dari dua baris: status murid (terdaftar di absen ke berapa, atau tidak terdaftar) dan jumlah murid dengan huruf awal tersebut.

| Masukan | Keluaran |
|---|---|
| 15 nama, dicari `Harsa_Rajendra` | `Murid terdaftar dan berada di urutan absen ke-10`, `Jumlah murid dengan huruf awal H: 2` |
| 5 nama, dicari `Zidan` | `Murid tidak terdaftar`, `Jumlah murid dengan huruf awal Z: 0` |

### 2. penduduk.go

```go
package main

import "fmt"

const NMAX int = 1000

type penduduk struct {
	nama  string
	tahun int
	kota  string
}

type tabPenduduk [NMAX]penduduk

func cariTahun(T tabPenduduk, n, th int, idx *int) {
	var i int = 0
	*idx = -1
	for i < n && *idx == -1 {
		if T[i].tahun == th {
			*idx = i
		}
		i++
	}
}

func tertuaTermuda(T tabPenduduk, n int, tua, muda *penduduk) {
	var i int
	*tua = T[0]
	*muda = T[0]
	for i = 1; i < n; i++ {
		if T[i].tahun < tua.tahun {
			*tua = T[i]
		}
		if T[i].tahun > muda.tahun {
			*muda = T[i]
		}
	}
}

func main() {
	var T tabPenduduk
	var n, i, th, idx int
	var tua, muda penduduk

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].kota)
	}
	fmt.Scan(&th)

	cariTahun(T, n, th, &idx)
	tertuaTermuda(T, n, &tua, &muda)

	if idx != -1 {
		fmt.Printf("%s %d %s ditemukan di index ke-%d\n", T[idx].nama, T[idx].tahun, T[idx].kota, idx)
	} else {
		fmt.Println("Data tidak ditemukan")
	}
	fmt.Printf("Penduduk tertua: %s (%d)\n", tua.nama, tua.tahun)
	fmt.Printf("Penduduk termuda: %s (%d)\n", muda.nama, muda.tahun)
}

```

##### Output
![Screenshot Output Soal 2](/praktikum/10-fungsi%20dan%20prosedur/prosedur/TP_Modul%2011/soal%202/image.png)

#### Deskripsi
Program menyimpan data penduduk (nama, tahun lahir, kota) lalu mencari penduduk berdasarkan tahun lahir, dan menampilkan yang tertua dan termuda. Ada dua prosedur:
- `cariTahun` mencari data pertama yang tahun lahirnya sama dengan yang dicari. Indeksnya dikirim lewat parameter `idx` (pointer), atau `-1` kalau tidak ada.
- `tertuaTermuda` mencari penduduk dengan tahun lahir terkecil (tertua) dan terbesar (termuda). Keduanya dikirim lewat parameter `tua` dan `muda` (pointer). Pencarian dimulai dari data pertama sebagai pembanding awal, lalu dibandingkan satu per satu dengan data lain, karena data tidak dijamin terurut.

Baris pertama keluaran berisi data penduduk beserta indeksnya (indeks mulai dari 0) atau `Data tidak ditemukan`. Dua baris berikutnya berisi penduduk tertua dan termuda, dan keduanya selalu ditampilkan.

| Masukan | Keluaran |
|---|---|
| 5 data, dicari `2003` | `Caca 2003 Surabaya ditemukan di index ke-2`, tertua `Andi (1999)`, termuda `Eka (2007)` |
| 4 data, dicari `1998` | `Ayu 1998 Solo ditemukan di index ke-1`, tertua `Ayu (1998)`, termuda `Dodi (2004)` |
| 5 data, dicari `2004` | `Data tidak ditemukan`, tertua `Andi (1999)`, termuda `Eka (2007)` |

## Kesimpulan
Lewat tugas ini terlihat bahwa prosedur cocok untuk pekerjaan yang menghasilkan lebih dari satu keluaran, seperti `cariMurid` yang mengembalikan status dan posisi sekaligus, atau `tertuaTermuda` yang menghasilkan dua data. Kuncinya ada pada parameter `out`, yang di Go dikirim sebagai pointer agar hasilnya sampai ke program utama.