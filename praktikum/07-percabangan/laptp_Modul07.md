# <h1 align="center">Tugas Pendahuluan Modul 07 - Percabangan</h1>
<p align="center">[Nama Praktikan] - [NIM]</p>

### 1. Perbedaan if, if-else, else if, dan switch

| Bentuk | Kegunaan |
|---|---|
| `if` | Menjalankan perintah hanya kalau kondisinya `true`. Kalau `false`, dilewati. |
| `if-else` | Memilih satu dari dua jalur: satu untuk `true`, satu untuk `false`. |
| `else if` | Menambah kondisi lain untuk pilihan yang lebih dari dua. Dicek berurutan dari atas. |
| `switch` | Memilih dari banyak `case`. Lebih rapi daripada `else if` yang panjang. |

**Dua perbedaan switch Go dengan switch Java:**
1. Go tidak otomatis lanjut ke `case` berikutnya, jadi tidak perlu `break`. Di `switch` Java bentuk klasik (`case x:`), tanpa `break` eksekusi akan terus turun ke `case` di bawahnya.
2. `switch` di Go boleh tanpa ekspresi, sehingga tiap `case` bisa berisi kondisi seperti `nilai >= 80`. Di Java, `switch` harus punya nilai yang diperiksa.

### 2. bilangan.go

```go
package main

import "fmt"

func main() {
	var bilangan int

	fmt.Print("Masukkan bilangan bulat: ")
	fmt.Scan(&bilangan)

	if bilangan == 0 {
		fmt.Println("Nol")
	} else {
		if bilangan%2 == 0 {
			fmt.Print("Genap, ")
		} else {
			fmt.Print("Ganjil, ")
		}

		if bilangan > 0 {
			fmt.Println("Positif")
		} else {
			fmt.Println("Negatif")
		}
	}
}

```

##### Output
![Screenshot Output Soal 2](/praktikum/07-percabangan/TP_Modul07/Soal2/image.png)

#### Deskripsi
Program menentukan apakah sebuah bilangan genap atau ganjil, serta positif atau negatif. Nol dicek paling awal karena punya keluaran sendiri. Genap atau ganjil ditentukan dari sisa bagi 2. Yang dicek sebaiknya `% 2 == 0` untuk genap, karena di Go sisa bagi bilangan ganjil negatif hasilnya `-1`, bukan `1`.

| Masukan | Keluaran |
|---|---|
| `8` | `Genap, Positif` |
| `-3` | `Ganjil, Negatif` |
| `0` | `Nol` |

### 3. hari.go

```go
package main

import (
	"fmt"
)

func main() {
	var nomorHari int

	fmt.Scan(&nomorHari)

	switch nomorHari {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	case 4:
		fmt.Println("Kamis")
	case 5:
		fmt.Println("Jumat")
	case 6:
		fmt.Println("Sabtu (akhir pekan)")
	case 7:
		fmt.Println("Minggu (akhir pekan)")
	default:
		fmt.Println("Nomor hari tidak valid")
	}
}

```

##### Output
![Screenshot Output Soal 3](/praktikum/07-percabangan/TP_Modul07/Soal3/image.png)

#### Deskripsi
Program mengubah nomor hari 1 sampai 7 menjadi nama hari (Senin sampai Minggu) dengan `switch`. Untuk Sabtu dan Minggu, ditambahkan keterangan `(akhir pekan)`. Nomor di luar rentang itu masuk ke `default` dan menampilkan `Nomor hari tidak valid`.

| Masukan | Keluaran |
|---|---|
| `3` | `Rabu` |
| `7` | `Minggu (akhir pekan)` |
| `9` | `Nomor hari tidak valid` |

### 4. terbesar.go

```go
package main

import (
	"fmt"
)

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)
	var terbesar int

	if a >= b && a >= c {
		terbesar = a
	} else if b >= a && b >= c {
		terbesar = b
	} else {
		terbesar = c
	}

	fmt.Println(terbesar)
}

```

##### Output
![Screenshot Output Soal 4](/praktikum/07-percabangan/TP_Modul07/Soal4/image.png)

#### Deskripsi
Program mencari bilangan terbesar dari tiga masukan dengan `if-else`. Pertama dicek apakah bilangan pertama lebih besar atau sama dengan dua lainnya. Kalau tidak, tinggal dibandingkan bilangan kedua dengan ketiga. Operator `>=` dipakai supaya tetap benar saat ada bilangan yang sama.

| Masukan | Keluaran |
|---|---|
| `4 9 2` | `9` |
| `7 7 3` | `7` |
| `-5 -2 -8` | `-2` |

## Kesimpulan
Dari tugas ini bisa dipahami bahwa `if`, `else if`, dan `switch` sama-sama dipakai untuk mengambil keputusan, hanya cocoknya berbeda. `if` enak untuk membandingkan nilai atau menggabungkan syarat, sedangkan `switch` lebih rapi untuk banyak pilihan seperti nama hari.