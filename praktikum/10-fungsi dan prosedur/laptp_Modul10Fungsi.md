# <h1 align="center">Tugas Pendahuluan Modul 10 - Fungsi</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

### 1. raport.go

```go
package main

import "fmt"

const NMAX int = 999

type rapot struct {
	matkul string
	nilai  int
}

type tabRapot [NMAX]rapot

func nilaiHuruf(x int) string {
	if x > 80 {
		return "A"
	} else if x > 70 {
		return "AB"
	} else if x > 65 {
		return "B"
	} else if x > 60 {
		return "BC"
	} else if x > 50 {
		return "C"
	} else if x > 40 {
		return "D"
	}
	return "E"
}

func rataRata(T tabRapot, n int) float64 {
	var i, total int
	if n == 0 {
		return 0
	}
	for i = 0; i < n; i++ {
		total += T[i].nilai
	}
	return float64(total) / float64(n)
}

func main() {
	var T tabRapot
	var n, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].matkul, &T[i].nilai)
	}

	for i = 0; i < n; i++ {
		fmt.Println(T[i].matkul, T[i].nilai, nilaiHuruf(T[i].nilai))
	}
	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}

```

##### Output
![Screenshot Output Soal 1](/praktikum/10-fungsi%20dan%20prosedur/TP_Modul%2010/soal%201/image.png)

#### Deskripsi
Program menampilkan nilai huruf tiap mata kuliah dan rata-rata seluruh nilai. Data disimpan dalam array bertipe bentukan `rapot` (nama mata kuliah dan nilai). Ada dua fungsi:
- `nilaiHuruf` mengubah nilai angka menjadi huruf. Pengecekan dimulai dari rentang tertinggi: di atas 80 `A`, di atas 70 `AB`, di atas 65 `B`, di atas 60 `BC`, di atas 50 `C`, di atas 40 `D`, dan sisanya `E`. Karena dicek berurutan, batas bawah tiap rentang tidak perlu ditulis lagi. Nilai tepat 80 masuk `AB`, bukan `A`.
- `rataRata` menjumlahkan seluruh nilai lalu membaginya dengan jumlah data. Totalnya dikonversi ke `float64` karena Go tidak mengubah tipe otomatis.

Keluarannya berupa satu baris per mata kuliah (nama, nilai angka, nilai huruf), lalu rata-rata dengan 2 angka di belakang koma.

| Masukan | Keluaran |
|---|---|
| `5`: Strukdat 98, Kalkulus 72, Basdat 64, Orkom 55, Matdis 81 | `A`, `AB`, `BC`, `C`, `A`, rata-rata `74.00` |
| `4`: Agama 92, Pancasila 66, English 45, AKA 38 | `A`, `B`, `D`, `E`, rata-rata `60.25` |

### 2. inputnilai.go

```go
package main

import "fmt"

const NMAX int = 100

type student struct {
	nim, name string
	grade     float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	var i int
	for i = 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}
	return -1
}

func rataRata(T students, n int) float64 {
	var i int
	var total float64
	if n == 0 {
		return 0
	}
	for i = 0; i < n; i++ {
		total += T[i].grade
	}
	return total / float64(n)
}

func main() {
	var T students
	var s student
	var n, i int

	fmt.Scan(&s.nim)
	for s.nim != "STOP" {
		fmt.Scan(&s.name, &s.grade)
		if cariNIM(T, n, s.nim) == -1 && n < NMAX {
			T[n] = s
			n++
		}
		fmt.Scan(&s.nim)
	}

	for i = 0; i < n; i++ {
		fmt.Println(T[i].nim, T[i].name, T[i].grade)
	}
	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}

```

##### Output
![Screenshot Output Soal 2](/praktikum/10-fungsi%20dan%20prosedur/TP_Modul%2010/soal%202/image.png)

#### Deskripsi
Program membersihkan data mahasiswa yang terinput dobel, lalu menghitung rata-rata nilainya. Data disimpan dalam array bertipe bentukan `student` (NIM, nama, nilai). Fungsi yang dipakai:
- `cariNIM` mencari NIM di data yang sudah tersimpan. Hasilnya indeks datanya, atau `-1` kalau tidak ketemu.
- `rataRata` menghitung rata-rata nilai dari data yang sudah bersih.

Alurnya, program membaca data satu per satu sampai NIM yang dimasukkan adalah `STOP`. Untuk setiap data, `cariNIM` dipanggil dulu. Kalau hasilnya `-1`, berarti NIM belum ada dan data disimpan. Kalau tidak, data dilewati. Dengan begitu hanya data pertama yang tersimpan, dan urutan input tetap terjaga.

Nilai dicetak apa adanya (misalnya `72.0` tampil `72`), sedangkan rata-rata memakai 2 angka di belakang koma.

| Masukan | Keluaran |
|---|---|
| 1030, 1041, lalu keduanya diulang, `STOP` | 2 data bersih, rata-rata `79.75` |
| 1030, 1041, 1030, 1055, 1041, 1060, 1060, `STOP` | 4 data bersih, rata-rata `83.44` |
| 10 baris dengan beberapa NIM berulang, `STOP` | 6 data bersih, rata-rata `82.17` |

## Kesimpulan
Lewat tugas ini terlihat bahwa fungsi membuat program lebih terstruktur. Konversi nilai huruf, pencarian NIM, dan penghitungan rata-rata masing-masing punya fungsi sendiri, sehingga `main` hanya mengatur alurnya. `cariNIM` juga menunjukkan bahwa fungsi bisa dipakai untuk memeriksa sesuatu sebelum data disimpan, supaya tidak ada duplikat.