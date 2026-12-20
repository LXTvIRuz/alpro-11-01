# <h1 align="center">Tugas Pendahuluan Modul 11 - Array</h1>
<p align="center">[Deta Arief Syahputra] - [109092600019]</p>

### 1. pelamar.go

```go
package main

import "fmt"

const NMAX int = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func bacaPelamar(A *applicants, n *int) {
	var id string
	*n = 0
	for *n < NMAX {
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		A[*n].id = id
		fmt.Scan(&A[*n].name, &A[*n].testGrade, &A[*n].testDuration)
		*n++
	}
}

func cetakPelamar(A applicants, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}
}

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	if m == 0 {
		return 0
	}
	return float64(total) / float64(m)
}

func main() {
	var A, B applicants
	var n, m int
	var batas float64

	bacaPelamar(&A, &n)
	fmt.Scan(&batas)

	fmt.Println("Data awal:")
	cetakPelamar(A, n)

	salinLolos(A, n, batas, &B, &m)

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		cetakPelamar(B, m)
		fmt.Println("Jumlah pelamar lolos:", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(B, m))
	}
}

```

##### Output
![Screenshot Output Soal 1](/praktikum/11-array/TP_Modul%2012/soal%201/image.png)

#### Deskripsi
Program menyaring pelamar yang lolos tes ke array kedua, lalu menghitung jumlah dan rata-rata durasi pengerjaannya. Data pelamar disimpan dalam array bertipe bentukan `applicant` (ID, nama, nilai tes, durasi). Ada dua subprogram:
- `salinLolos` menelusuri array `A` dan menyalin setiap pelamar yang nilainya lebih besar atau sama dengan batas ke array `B`, sesuai urutan kemunculan. Array `B` dikirim sebagai pointer dan jumlah pelamar lolos `m` dikirim lewat parameter `out` (pointer).
- `rataDurasi` (fungsi) menjumlahkan durasi semua pelamar di `B`, lalu membaginya dengan `m`. Totalnya dikonversi ke `float64` dulu.

Data dibaca sampai ID `END`, lalu batas kelulusan dibaca setelahnya. Keluarannya berisi data awal, daftar pelamar lolos, jumlah pelamar lolos, dan rata-rata durasi (2 angka di belakang koma). Nilai tes dan batas ditampilkan dengan 1 angka di belakang koma. Kalau tidak ada yang lolos, program menampilkan `Tidak ada pelamar yang lolos` dan tidak menghitung rata-rata, karena pembaginya nol.

| Masukan | Keluaran |
|---|---|
| 5 pelamar, batas `85` | 4 lolos, rata-rata durasi `48.75` menit |
| 5 pelamar, batas `80` | 3 lolos, rata-rata durasi `41.67` menit |
| 2 pelamar, batas `75` | `Tidak ada pelamar yang lolos` |

### 2. nama.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(A[i])
		if i < n-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i > p-1; i-- {
		A[i] = A[i-1]
	}
	A[p-1] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	for i := q - 1; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	A[*n-1] = ""
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	bacaData(&A, n)
	fmt.Scan(&p, &x)
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}

```

##### Output
![Screenshot Output Soal 2](/praktikum/11-array/TP_Modul%2012/soal%202/image.png)

#### Deskripsi
Program menyisipkan sebuah nama ke array pada posisi P, lalu menghapus nama pada posisi Q. Posisi dihitung mulai dari 1, dan Q dihitung setelah penyisipan. Subprogram yang dipakai:
- `bacaData` membaca `n` nama ke dalam array.
- `cetakData` menampilkan semua nama, dipisah koma dan diakhiri titik.
- `sisipData` menyisipkan nama `x` di posisi `p`. Elemen dari belakang digeser satu langkah ke kanan sampai posisi `p` kosong, lalu `x` diisi di sana dan `n` bertambah 1. Menyisipkan di posisi `n+1` berarti menaruh nama di akhir, tanpa ada yang digeser.
- `hapusData` menghapus nama di posisi `q`. Elemen sesudahnya digeser satu langkah ke kiri menimpa posisi `q`, lalu `n` berkurang 1.

Array dan `n` pada kedua prosedur terakhir berubah, jadi dikirim sebagai pointer. Keluarannya tiga baris: data awal, data setelah penyisipan, dan data setelah penghapusan.

| Masukan | Keluaran |
|---|---|
| `3`, `Hana Tara Hata`, sisip `Rina` di 2, hapus posisi 4 | `Hana, Rina, Tara.` |
| `5`, `Ali Raib Seli Ily Batozar`, sisip `Zara` di 1, hapus posisi 3 | `Zara, Ali, Seli, Ily, Batozar.` |
| `10` nama, sisip `Yuna` di 11, hapus posisi 1 | `Mata, Gill, Kay, ..., Cara, Yuna.` |

## Kesimpulan
Lewat tugas ini terlihat bahwa operasi pada array umumnya berupa penelusuran dan penggeseran elemen. Menyalin data dengan syarat butuh array kedua, sedangkan menyisipkan dan menghapus dilakukan dengan menggeser elemen. Karena array di Go disalin saat dikirim ke subprogram, array dan `n` yang berubah dikirim sebagai pointer agar hasilnya terlihat di program utama.