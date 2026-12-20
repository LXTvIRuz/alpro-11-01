# <h1 align="center">Laporan Praktikum Modul 10 - Fungsi</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

## Dasar Teori

### A. Fungsi
Fungsi adalah sekumpulan perintah yang diberi nama dan dapat dipanggil berulang kali dari bagian program lain. Tujuannya supaya program lebih rapi, tidak menulis kode yang sama berkali-kali, dan lebih mudah diperbaiki. Berbeda dengan prosedur, fungsi **mengembalikan sebuah nilai** (return value) yang bisa langsung dipakai oleh pemanggilnya, misalnya disimpan ke variabel atau dicetak.

### B. Penulisan Fungsi di Go
Fungsi di Go ditulis dengan kata kunci `func`, diikuti nama, daftar parameter beserta tipenya, dan tipe nilai yang dikembalikan. Nilai dikembalikan dengan `return` (The Go Authors, n.d.). Tipe data pada Go ketat, jadi nilai bertipe `int` tidak otomatis menjadi `float64`. Kalau ingin menghitung rata-rata dari `int`, nilainya harus dikonversi dulu, misalnya `float64(total)`.

### C. Array sebagai Parameter
Saat array dikirim ke fungsi, Go menyalin isinya karena parameter dikirim sebagai nilai (The Go Authors, n.d.). Untuk fungsi yang hanya membaca data, seperti menghitung rata-rata atau mencari nilai tertinggi, hal ini tidak masalah. Panjang data yang sebenarnya dipakai dikirim lewat parameter `n`, sebab array dibuat dengan ukuran tetap `NMAX`.

## Guided

### 1. player.go

```go
package main

import "fmt"

// Fungsi untuk mengecek tahun kabisat
func kabisat(tahun int) bool {
	return (tahun%4 == 0 && tahun%100 != 0) || (tahun%400 == 0)
}

// Fungsi untuk mengembalikan jumlah hari pada bulan tertentu dalam suatu tahun
func jumlahHari(bulan, tahun int) int {
	var hari int
	if bulan == 2 {
		if kabisat(tahun) {
			hari = 29
		} else {
			hari = 28
		}
	} else if bulan == 4 || bulan == 6 || bulan == 9 || bulan == 11 {
		hari = 30
	} else {
		hari = 31
	}
	return hari
}

// Fungsi untuk menghitung hari ke-berapa dalam tahun tersebut menggunakan perulangan
func hariKe(tanggal, bulan, tahun int) int {
	var total int = 0
	var i int
	for i = 1; i < bulan; i++ {
		total = total + jumlahHari(i, tahun)
	}
	total = total + tanggal
	return total
}

func main() {
	var tanggal, bulan, tahun int
	fmt.Scan(&tanggal, &bulan, &tahun)

	// Menghitung urutan hari dalam tahun
	urutanHari := hariKe(tanggal, bulan, tahun)

	// Menentukan jumlah total hari dalam satu tahun (kabisat = 366, biasa = 365)
	var totalHariTahun int
	if kabisat(tahun) {
		totalHariTahun = 366
	} else {
		totalHariTahun = 365
	}

	// Menghitung sisa hari hingga akhir tahun
	sisaHari := totalHariTahun - urutanHari

	// Menampilkan keluaran sesuai format
	fmt.Printf("Hari ke-%d\n", urutanHari)
	fmt.Printf("Sisa hari dalam tahun %d: %d\n", tahun, sisaHari)
}

```

#### Deskripsi
Program mengolah skor pemain turnamen game. Datanya disimpan dalam array bertipe bentukan `player` yang berisi nickname dan score. Tiga perhitungan dibuat dalam fungsi terpisah, lalu dipanggil dari `main`:
- `rataRata` menjumlahkan semua skor, lalu membaginya dengan `n`. Total dikonversi ke `float64` supaya hasilnya desimal.
- `idxTertinggi` mengembalikan indeks pemain dengan skor tertinggi. Pembandingnya memakai `>` (bukan `>=`), jadi kalau ada skor yang sama, yang pertama muncul tetap terpilih.
- `hitungDiAtas` menghitung berapa pemain yang skornya lebih besar dari batas. Batas yang dipakai adalah rata-rata dari fungsi pertama.

`main` hanya membaca data, memanggil ketiga fungsi, dan mencetak hasilnya. Rata-rata ditampilkan dengan 2 angka di belakang koma.

| Masukan | Keluaran |
|---|---|
| 10 pemain (skor tertinggi `Zav826ie` 9778) | Rata-rata `8883.30`, terbaik `Zav826ie (9778)`, di atas rata-rata `5` |
| 7 pemain (skor tertinggi `keydae` 10232) | Rata-rata `9841.71`, terbaik `keydae (10232)`, di atas rata-rata `3` |

## Unguided

### 1. gempa.go

```go
package main

import "fmt"

const NMAX int = 999

type gempa struct {
	nama      string
	tahun     int
	magnitudo float64
}

type tabGempa [NMAX]gempa

func kategori(m float64) string {
	if m < 4.0 {
		return "Minor"
	} else if m < 6.0 {
		return "Sedang"
	} else if m < 7.0 {
		return "Kuat"
	}
	return "Besar"
}

func rataMagnitudo(T tabGempa, n int) float64 {
	var total float64
	for i := 0; i < n; i++ {
		total += T[i].magnitudo
	}
	return total / float64(n)
}

func idxTerkuat(T tabGempa, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].magnitudo > T[idx].magnitudo {
			idx = i
		}
	}
	return idx
}

func hitungKategori(T tabGempa, n int, k string) int {
	jumlah := 0
	for i := 0; i < n; i++ {
		if kategori(T[i].magnitudo) == k {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var T tabGempa
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].magnitudo)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %.1f %s\n", T[i].nama, T[i].tahun, T[i].magnitudo, kategori(T[i].magnitudo))
	}

	fmt.Printf("Rata-rata magnitudo: %.2f\n", rataMagnitudo(T, n))

	idx := idxTerkuat(T, n)
	fmt.Printf("Gempa terkuat: %s %d %.1f\n", T[idx].nama, T[idx].tahun, T[idx].magnitudo)

	fmt.Printf("Jumlah gempa kategori Besar: %d\n", hitungKategori(T, n, "Besar"))
}

```

##### Output
![Screenshot Output Unguided](/praktikum/10-fungsi%20dan%20prosedur/Unguided/image.png)

#### Deskripsi
Program mengolah data gempa yang berisi nama wilayah, tahun, dan magnitudo. Ada empat fungsi:
- `kategori` mengubah magnitudo menjadi kategori: di bawah 4.0 `Minor`, 4.0 sampai di bawah 6.0 `Sedang`, 6.0 sampai di bawah 7.0 `Kuat`, dan 7.0 ke atas `Besar`.
- `rataMagnitudo` menghitung rata-rata magnitudo seluruh data.
- `idxTerkuat` mencari indeks gempa dengan magnitudo terbesar. Kalau ada yang sama, yang pertama muncul dipilih.
- `hitungKategori` menghitung banyaknya gempa dengan kategori tertentu. Fungsi ini memanggil `kategori` untuk setiap data, lalu membandingkan hasilnya dengan kategori yang dicari, sesuai ketentuan soal.

Setiap gempa dicetak bersama kategorinya (magnitudo 1 angka di belakang koma), lalu rata-rata (2 angka di belakang koma), gempa terkuat, dan jumlah gempa kategori `Besar`.

| Masukan | Keluaran |
|---|---|
| `Aceh 2004 9.1`, `Palu 2018 7.5`, `Cianjur 2022 5.6` | Rata-rata `7.40`, terkuat `Aceh 2004 9.1`, Besar `2` |
| 5 data (`Aceh` dan `Jepang` sama-sama 9.1) | Rata-rata `7.98`, terkuat `Aceh 2004 9.1`, Besar `4` |
| 4 data (`Banten 2022 6.1` tertinggi) | Rata-rata `4.80`, terkuat `Banten 2022 6.1`, Besar `0` |

## Kesimpulan
Dari praktikum ini dipelajari bahwa fungsi membantu memecah program menjadi bagian kecil yang punya satu tugas dan mengembalikan hasil. Dengan begitu, `main` jadi lebih singkat dan setiap perhitungan lebih mudah diuji sendiri. Fungsi juga bisa dipakai oleh fungsi lain, seperti `hitungKategori` yang memanggil `kategori`. Selain itu, perlu diingat bahwa Go tidak mengubah tipe data secara otomatis, sehingga konversi ke `float64` perlu dilakukan saat menghitung rata-rata.
