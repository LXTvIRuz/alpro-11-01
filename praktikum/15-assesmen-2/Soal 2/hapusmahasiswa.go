package main

import "fmt"

const NMAX int = 100

type mahasiswa struct {
	nim, nama, prodi string
}

type arrmahasiswa [NMAX]mahasiswa

func inputdata(A *arrmahasiswa, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].nim, &A[i].nama, &A[i].prodi)
	}
}

func caridata(A arrmahasiswa, n int, nim string) int {
	idx := -1
	i := 0
	for i < n && idx == -1 {
		if A[i].nim == nim {
			idx = i
		}
		i++
	}
	return idx
}

func hapusdata(A *arrmahasiswa, n *int, idx int) {
	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n = *n - 1
}

func cetakdata(A arrmahasiswa, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(A[i].nim, A[i].nama, A[i].prodi)
	}
}

func main() {
	var A arrmahasiswa
	var n int
	var nim string

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}
	inputdata(&A, n)
	fmt.Scan(&nim)

	idx := caridata(A, n, nim)
	fmt.Println("Index:", idx)
	if idx == -1 {
		fmt.Println("Tidak ada data yang dihapus")
	} else {
		hapusdata(&A, &n, idx)
	}
	cetakdata(A, n)
}
