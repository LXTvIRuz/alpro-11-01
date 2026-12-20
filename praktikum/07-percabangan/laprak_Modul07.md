# <h1 align="center">Laporan Praktikum Modul 07 - Percabangan</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

## Dasar Teori

### A. Percabangan if
Percabangan membuat program memilih perintah yang dijalankan berdasarkan kondisi. Di Go, `if` menjalankan blok perintah kalau kondisinya `true`, dan `else` dipakai untuk keadaan sebaliknya (The Go Authors, n.d.). Kalau pilihannya lebih dari dua, bisa disambung dengan `else if`. Kondisi dicek dari atas, dan hanya cabang pertama yang terpenuhi yang dijalankan.

### B. Percabangan switch
`switch` cocok dipakai saat satu nilai punya banyak kemungkinan, misalnya operator kalkulator atau nomor zona. Go tidak melanjutkan ke `case` berikutnya secara otomatis, jadi tidak perlu `break`. Kalau tidak ada `case` yang cocok, bagian `default` yang dijalankan (The Go Authors, n.d.).

### C. Operator Relasional dan Logika
Operator relasional (`==`, `!=`, `<`, `<=`, `>`, `>=`) dipakai untuk membandingkan nilai. Operator logika `&&` (dan), `||` (atau), dan `!` (bukan) dipakai untuk menggabungkan atau membalik kondisi.

## Guided

### 1. kabisat.go

```go
package main

import "fmt"

func main() {
	var tahun int
	fmt.Scan(&tahun)

	if (tahun%4 == 0 && tahun%100 != 0) || (tahun%400 == 0) {
		fmt.Println("ya")
	} else {
		fmt.Println("tidak")
	}
}

```

##### Output
![Screenshot Output Guided](/praktikum/07-percabangan/Guided/Soal1/image.png)

#### Deskripsi
Program menentukan apakah suatu tahun termasuk tahun kabisat. Syaratnya, tahun habis dibagi 4 tetapi tidak habis dibagi 100, atau habis dibagi 400. Pengecekan "habis dibagi" memakai operator `%`, yaitu sisa baginya harus 0.

| Masukan | Keluaran |
|---|---|
| `2024` | `Ya` |
| `1900` | `Tidak` |
| `2000` | `Ya` |

### 2. segitiga.go

```go
package main

import "fmt"

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)

	if a <= 0 || b <= 0 || c <= 0 || a+b <= c || a+c <= b || b+c <= a {
		fmt.Println("Bukan Segitiga")
	} else if a == b && b == c {
		fmt.Println("Segitiga Sama Sisi")
	} else if a == b || b == c || a == c {
		fmt.Println("Segitiga Sama Kaki")
	} else {
		fmt.Println("Segitiga Sembarang")
	}

}

```

##### Output
![Screenshot Output Guided](/praktikum/07-percabangan/Guided/Soal2/image.png)

#### Deskripsi
Program menentukan jenis segitiga dari tiga panjang sisi. Urutan pengecekannya penting:
1. Cek dulu apakah bisa membentuk segitiga. Semua sisi harus lebih dari 0, dan jumlah dua sisi mana pun harus lebih besar dari sisi ketiga.
2. Kalau ketiga sisi sama, berarti segitiga sama sisi.
3. Kalau ada dua sisi yang sama, berarti segitiga sama kaki.
4. Selain itu, segitiga sembarang.

| Masukan | Keluaran |
|---|---|
| `5 5 5` | `Segitiga sama sisi` |
| `5 5 8` | `Segitiga sama kaki` |
| `4 6 7` | `Segitiga sembarang` |
| `1 2 10` | `Bukan segitiga` |

### 3. kalkulator.go

```go
package main

import "fmt"

func main() {
	var a, b int
	var op string
	fmt.Scan(&a, &op, &b)

	switch op {
	case "+":
		fmt.Println(a + b)
	case "-":
		fmt.Println(a - b)
	case "*":
		fmt.Println(a * b)
	case "/":
		if b == 0 {
			fmt.Println("Error: Pembagian dengan nol")
		} else {
			fmt.Printf("%.2f\n", float64(a)/float64(b))
		}
	case "%":
		if b == 0 {
			fmt.Println("Error: Modulus dengan nol")
		} else {
			fmt.Println(a % b)
		}
	default:
		fmt.Println("Error: Operator tidak valid")
	}
}

```

##### Output
![Screenshot Output Guided](/praktikum/07-percabangan/Guided/Soal3/image.png)

#### Deskripsi
Program ini adalah kalkulator sederhana yang memakai `switch` untuk memilih operasi sesuai operator yang dimasukkan. Penjumlahan, pengurangan, perkalian, dan sisa bagi menghasilkan bilangan bulat. Khusus pembagian, kedua bilangan diubah ke `float64` dulu supaya hasilnya desimal, lalu ditampilkan dengan 2 angka di belakang koma.

Untuk `/` dan `%`, bilangan kedua dicek dulu karena tidak boleh membagi dengan nol. Operator di luar daftar masuk ke `default`.

| Masukan | Keluaran |
|---|---|
| `10 + 5` | `15` |
| `7 / 2` | `3.50` |
| `17 % 5` | `2` |
| `8 / 0` | `Error: pembagian dengan nol` |
| `9 ^ 2` | `Operator tidak valid` |

### 4. ongkir.go

```go
package main

import (
	"fmt"
	"math"
)

func main() {
	var berat float64
	var zona int
	var layanan string

	fmt.Scan(&berat, &zona, &layanan)

	if berat > 30 {
		fmt.Println("Berat melebihi batas maksimal (30KG)")
		return
	}

	var tarifperkg int

	switch zona {
	case 1:
		tarifperkg = 10000
	case 2:
		tarifperkg = 15000
	case 3:
		tarifperkg = 25000
	default:
		fmt.Println("Zona tidak Valid")
		return
	}

	beratbulat := int(math.Ceil(berat))
	total := beratbulat * tarifperkg

	if layanan == "Express" {
		total += total / 2
	}

	fmt.Println(beratbulat)
	fmt.Println(total)
}

```

##### Output
![Screenshot Output Guided](/praktikum/07-percabangan/Guided/Soal4/image.png)

#### Deskripsi
Program menghitung ongkos kirim dari berat paket, zona, dan jenis layanan. Kalau berat lebih dari 30 kg, program langsung menampilkan pesan batas maksimum. Kalau tidak, berat dibulatkan ke atas dengan `math.Ceil()`, lalu tarif per kg ditentukan dengan `switch` berdasarkan zona. Zona selain 1, 2, dan 3 dianggap tidak valid.

Ongkos kirim didapat dari berat dikali tarif. Untuk layanan `Express`, ongkosnya ditambah 50%. Hasil akhirnya ditampilkan sebagai bilangan bulat supaya angka besar tidak muncul dalam bentuk notasi ilmiah.

| Masukan | Keluaran |
|---|---|
| `2.3`, `1`, `Reguler` | `3`, `30000` |
| `4.5`, `2`, `Express` | `5`, `112500` |
| `35`, `1`, `Reguler` | `Berat melebihi batas maksimum (30 kg)` |

## Unguided

### 1. besok.go

```go
package main

import "fmt"

func kabisat(tahun int) bool {
	return (tahun%4 == 0 && tahun%100 != 0) || tahun%400 == 0
}

func hariDalamBulan(bulan, tahun int) int {
	switch bulan {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if kabisat(tahun) {
			return 29
		}
		return 28
	}
	return 0
}

func main() {
	var tgl, bln, thn int
	fmt.Scan(&tgl, &bln, &thn)

	if bln < 1 || bln > 12 || tgl < 1 || tgl > hariDalamBulan(bln, thn) {
		fmt.Println("Tidak valid")
		return
	}

	tgl++
	if tgl > hariDalamBulan(bln, thn) {
		tgl = 1
		bln++
		if bln > 12 {
			bln = 1
			thn++
		}
	}

	fmt.Println("Valid")
	fmt.Printf("%d/%d/%d\n", tgl, bln, thn)
}

```

##### Output
![Screenshot Output Unguided](/praktikum/07-percabangan/Unguided/soal1/output.png)

#### Deskripsi
Program memeriksa apakah sebuah tanggal valid, lalu menampilkan tanggal besoknya. Pertama, bulan harus antara 1 dan 12. Setelah itu jumlah hari di bulan tersebut ditentukan, termasuk Februari yang bergantung pada tahun kabisat. Tanggal dianggap valid kalau nilainya dari 1 sampai jumlah hari itu.

Untuk mencari besok, tanggal ditambah 1. Kalau melewati jumlah hari, tanggal kembali ke 1 dan bulan bertambah. Kalau bulan melewati 12, bulan kembali ke 1 dan tahun bertambah.

| Masukan | Keluaran |
|---|---|
| `28 2 2024` | Valid, `29/2/2024` |
| `28 2 2023` | Valid, `1/3/2023` |
| `31 12 2025` | Valid, `1/1/2026` |
| `31 4 2025` | Tidak valid |

<!-- Soal 2: simpan SATU saja sesuai NIM mod 3 (0 = A, 1 = B, 2 = C), hapus dua lainnya -->


### 2. bmi.go (Soal B)

```go
package main

import "fmt"

func main() {
	var berat, tinggiCm float64
	fmt.Scan(&berat, &tinggiCm)

	tinggi := tinggiCm / 100
	bmi := berat / (tinggi * tinggi)

	fmt.Printf("%.2f\n", bmi)

	if bmi < 18.5 {
		fmt.Println("Kurus")
	} else if bmi < 25 {
		fmt.Println("Normal")
	} else if bmi < 30 {
		fmt.Println("Gemuk")
	} else {
		fmt.Println("Obesitas")
	}
}

```

##### Output
![Screenshot Output Unguided](/praktikum/07-percabangan/Unguided/soal2/output.png)

#### Deskripsi
Program menghitung BMI dari berat (kg) dan tinggi (cm). Tinggi dibagi 100 dulu supaya menjadi meter, lalu berat dibagi kuadrat tinggi. Hasilnya ditampilkan dengan 2 angka di belakang koma, diikuti kategorinya: Kurus (di bawah 18.5), Normal (18.5 sampai di bawah 25), Gemuk (25 sampai di bawah 30), dan Obesitas (30 ke atas).

| Masukan | Keluaran |
|---|---|
| `70`, `175` | `22.86`, `Normal` |
| `95`, `170` | `32.87`, `Obesitas` |



## Kesimpulan
Dari praktikum ini, percabangan `if` dan `switch` bisa dipakai untuk berbagai kasus, mulai dari menentukan tahun kabisat, jenis segitiga, sampai menghitung biaya dengan beberapa aturan. `if` lebih pas untuk kondisi berupa rentang atau gabungan syarat, sedangkan `switch` lebih rapi untuk pilihan nilai yang sudah pasti. Urutan pengecekan juga perlu diperhatikan, terutama untuk memeriksa masukan yang tidak valid lebih dulu.
