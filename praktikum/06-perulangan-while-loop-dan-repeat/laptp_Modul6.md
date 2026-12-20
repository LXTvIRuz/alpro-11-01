# <h1 align="center">Tugas Pendahuluan Modul 06 - Perulangan While</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

### 1. lulus.go

```go
package main

import (
	"fmt"
)

func main() {
	var nilai int

	for {
		fmt.Print("Masukkan nilai Anda: ")
		fmt.Scan(&nilai)

		if nilai == -1 {
			fmt.Println("Program selesai.")
			break
		}

		if nilai >= 60 {
			fmt.Println("Anda lulus ujian.")
		} else {
			fmt.Println("Anda tidak lulus ujian.")
		}
	}
}

```

##### Output
![Screenshot Output Soal 1](/praktikum/06-perulangan-while-loop-dan-repeat/TP_Modul06/Soal1/image.png)

#### Deskripsi
Program meminta nilai ujian secara berulang sampai pengguna memasukkan `-1`. Untuk setiap nilai, kalau nilainya 60 atau lebih, muncul pesan `Anda lulus ujian.` Kalau kurang dari 60, muncul `Anda tidak lulus ujian.`

Angka `-1` berfungsi sebagai tanda berhenti (*sentinel*), jadi tidak ikut dinilai. Setelah perulangan selesai, program menampilkan `Program selesai.`

| Masukan | Keluaran |
|---|---|
| `80` | `Anda lulus ujian.` |
| `59` | `Anda tidak lulus ujian.` |
| `-1` | `Program selesai.` |

### 2. deret.go

```go
package main

import (
	"fmt"
)

func main() {
	var n int
	fmt.Scan(&n)

	sum := 0
	i := 1

	for i <= n {
		sum += i
		i++
	}

	fmt.Println(sum)
}

```

##### Output
![Screenshot Output Soal 2](/praktikum/06-perulangan-while-loop-dan-repeat/TP_Modul06/Soal2/image.png)

#### Deskripsi
Program menjumlahkan deret `1 + 2 + 3 + ... + n`. Disiapkan satu variabel penghitung yang mulai dari 1 dan satu variabel total yang mulai dari 0. Selama penghitung belum melewati `n`, nilainya ditambahkan ke total, lalu penghitung naik 1.

| Masukan | Perhitungan | Keluaran |
|---|---|---|
| `5` | 1 + 2 + 3 + 4 + 5 | `15` |
| `3` | 1 + 2 + 3 | `6` |

### 3. duaterendah.go

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	var n int
	fmt.Scan(&n)

	terendah1 := math.MaxInt
	terendah2 := math.MaxInt

	var namaTerendah1, namaTerendah2 string

	i := 0

	for i < n {
		var nama string
		var nilai int
		fmt.Scan(&nama, &nilai)

		if nilai < terendah1 {
			terendah2 = terendah1
			namaTerendah2 = namaTerendah1

			terendah1 = nilai
			namaTerendah1 = nama
		} else if nilai < terendah2 {
			terendah2 = nilai
			namaTerendah2 = nama
		}

		i++
	}

	fmt.Println(namaTerendah1)
	fmt.Println(namaTerendah2)
}

```

##### Output
![Screenshot Output Soal 3](/praktikum/06-perulangan-while-loop-dan-repeat/TP_Modul06/Soal3/image.png)

#### Deskripsi
Program mencari dua siswa dengan nilai paling rendah. Data nama dan nilai dibaca satu per satu sebanyak `n` kali, sambil menyimpan dua posisi: terendah dan kedua terendah. Keduanya diberi nilai awal yang sangat besar supaya data pertama pasti masuk.

Setiap ada data baru:
- Kalau nilainya lebih kecil dari yang terendah, data terendah yang lama turun menjadi kedua terendah, lalu data baru menjadi terendah.
- Kalau tidak, tetapi masih lebih kecil dari yang kedua terendah, data baru hanya menggantikan posisi kedua.

Program ini mengasumsikan jumlah siswa minimal 2 dan nama ditulis tanpa spasi.

| Masukan | Keluaran |
|---|---|
| `4`, `Ali 78`, `Budi 85`, `Citra 65`, `Dian 79` | `Citra`, `Ali` |

### 4. biaya.go

```go
package main

import (
	"fmt"
)

func main() {
	var n int
	fmt.Scan(&n)

	biaya := 10000000.0

	for i := 2; i <= n; i++ {
		biaya = biaya * 1.06
	}

	fmt.Printf("%.0f\n", biaya)
}

```

##### Output
![Screenshot Output Soal 4](/praktikum/06-perulangan-while-loop-dan-repeat/TP_Modul06/Soal4/image.png)

#### Deskripsi
Program menghitung biaya kuliah pada tahun ke-`n`. Biaya tahun pertama Rp 10.000.000, lalu naik 6% setiap tahun, atau sama dengan dikali `1.06`. Perulangan dimulai dari tahun 1 dan berjalan selama belum sampai tahun ke-`n`, sehingga kenaikannya terjadi sebanyak `n - 1` kali.

Biaya disimpan dalam `float64` karena hasilnya bisa berupa desimal, lalu ditampilkan dengan format `%.0f` agar dibulatkan ke rupiah terdekat.

| Masukan | Keluaran |
|---|---|
| `1` | `10000000` |
| `5` | `12624770` |

## Kesimpulan
Lewat tugas ini dipelajari bahwa perulangan while bisa dipakai untuk berbagai kebutuhan, mulai dari membaca masukan sampai ada tanda berhenti, menjumlahkan deret, mencari nilai terendah, sampai menghitung kenaikan biaya per tahun. Kuncinya ada pada nilai awal, kondisi berhenti, dan perubahan variabel di setiap putaran.