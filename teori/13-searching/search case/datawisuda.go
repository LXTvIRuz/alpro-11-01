package main

import "fmt"

const NMAX = 1000

type Wisudawan struct {
	NIM      string
	Nama     string
	EPRT     int
	Semester int
	IPK      float64
}

type tabWisudawan [NMAX]Wisudawan

// procedure: membaca data sampai baris "none" (atau array penuh)
func isiData(T *tabWisudawan, n *int) {
	var nim string
	*n = 0
	for *n < NMAX {
		_, err := fmt.Scan(&nim)
		if err != nil || nim == "none" {
			break
		}
		T[*n].NIM = nim
		fmt.Scan(&T[*n].Nama, &T[*n].EPRT, &T[*n].Semester, &T[*n].IPK)
		*n++
	}
}

// function: EPRT tertinggi
func eprtTertinggi(T tabWisudawan, n int) int {
	max := T[0].EPRT
	for i := 1; i < n; i++ {
		if T[i].EPRT > max {
			max = T[i].EPRT
		}
	}
	return max
}

// function: IPK terendah
func ipkTerendah(T tabWisudawan, n int) float64 {
	min := T[0].IPK
	for i := 1; i < n; i++ {
		if T[i].IPK < min {
			min = T[i].IPK
		}
	}
	return min
}

// function: rata-rata jumlah semester
func rataSemester(T tabWisudawan, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].Semester
	}
	return float64(total) / float64(n)
}

func main() {
	var data tabWisudawan
	var n int

	isiData(&data, &n)

	if n == 0 {
		fmt.Println("Tidak ada data")
	} else {
		fmt.Println("EPRT tertinggi:", eprtTertinggi(data, n))
		fmt.Printf("IPK terendah: %.2f\n", ipkTerendah(data, n))
		fmt.Printf("Rata-rata semester: %.2f\n", rataSemester(data, n))
	}
}
