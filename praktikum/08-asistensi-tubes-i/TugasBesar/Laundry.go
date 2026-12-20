package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Ketentuan tarif dan diskon
const (
	tarifReguler = 5000 // Rp per kg
	tarifEkspres = 8000 // Rp per kg
	batasDiskon  = 10.0 // berat minimal kg untuk dapat diskon
	persenDiskon = 0.10 // diskon 10%
)

// Tipe bentukan untuk satu nota
type Nota struct {
	ID      string
	Nama    string
	Berat   float64
	Layanan int // 1 = Reguler, 2 = Ekspres
	Biaya   float64
	Diskon  float64
	Total   float64
}

// Scanner dipakai supaya nama berspasi seperti "Budi Santoso" terbaca utuh
var input = bufio.NewScanner(os.Stdin)

// baca membaca satu baris input.
func baca() string {
	if !input.Scan() {
		fmt.Println("\nInput berakhir, program dihentikan.")
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}

// Langkah 2: input nama
func bacaNama() string {
	for {
		fmt.Print("\nNama pelanggan : ")
		nama := baca()
		if nama != "" {
			return nama
		}
		fmt.Println("Nama tidak boleh kosong")
	}
}

// Langkah 3: buat ID
func buatID(daftar []Nota, nama string) string {
	kembar := 0
	for _, n := range daftar {
		if strings.EqualFold(n.Nama, nama) { // "budi" dan "Budi" dianggap sama
			kembar++
		}
	}
	if kembar == 0 {
		return nama
	}
	return fmt.Sprintf("%s %d", nama, kembar+1)
}

// Langkah 4: input berat + validasi
func bacaBerat() float64 {
	for {
		fmt.Print("Berat cucian (kg): ")
		teks := strings.Replace(baca(), ",", ".", 1) // "2,5" dianggap 2.5
		berat, err := strconv.ParseFloat(teks, 64)
		if err != nil || berat <= 0 || math.IsNaN(berat) || math.IsInf(berat, 0) {
			fmt.Println("Berat tidak valid")
			continue
		}
		return berat
	}
}

// Langkah 5: input layanan + validasi
func bacaLayanan() int {
	for {
		fmt.Println("Layanan: 1 = Reguler, 2 = Ekspres")
		fmt.Print("Pilih layanan  : ")
		pilihan, err := strconv.Atoi(baca())
		if err == nil && (pilihan == 1 || pilihan == 2) {
			return pilihan
		}
		fmt.Println("Pilihan salah")
	}
}

// Langkah 6 dan 7: tarif, biaya, diskon, total
func hitung(berat float64, layanan int) (biaya, diskon, total float64) {
	tarif := float64(tarifReguler)
	if layanan == 2 {
		tarif = tarifEkspres
	}
	biaya = berat * tarif
	if berat >= batasDiskon {
		diskon = persenDiskon * biaya
	}
	total = biaya - diskon
	return
}

func namaLayanan(layanan int) string {
	if layanan == 2 {
		return "Ekspres"
	}
	return "Reguler"
}

// rupiah mengubah 45000 menjadi "Rp45.000"
func rupiah(x float64) string {
	s := strconv.FormatFloat(x, 'f', 0, 64)
	var hasil []byte
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			hasil = append(hasil, '.')
		}
		hasil = append(hasil, s[i])
	}
	return "Rp" + string(hasil)
}

// Langkah 8: cetak nota
func cetakNota(n Nota) {
	fmt.Println("\n========== NOTA LAUNDRY ==========")
	fmt.Printf("ID Nota  : %s\n", n.ID)
	fmt.Printf("Berat    : %g kg\n", n.Berat)
	fmt.Printf("Layanan  : %s\n", namaLayanan(n.Layanan))
	fmt.Printf("Biaya    : %s\n", rupiah(n.Biaya))
	fmt.Printf("Diskon   : %s\n", rupiah(n.Diskon))
	fmt.Printf("Total    : %s\n", rupiah(n.Total))
	fmt.Println("==================================")
}

// Langkah 10: tanya lanjut atau tidak
func tanyaLanjut() bool {
	for {
		fmt.Print("\nProses pelanggan lain? (y/t): ")
		jawab := strings.ToLower(baca())
		if jawab == "y" {
			return true
		}
		if jawab == "t" {
			return false
		}
		fmt.Println("Ketik y atau t saja")
	}
}

// Langkah 11: daftar semua nota
func daftarNota(daftar []Nota) {
	fmt.Println("\n================= DAFTAR SEMUA NOTA =================")
	fmt.Printf("%-4s %-18s %-8s %-9s %-11s %-10s %-11s\n",
		"No", "ID", "Berat", "Layanan", "Biaya", "Diskon", "Total")
	for i, n := range daftar {
		fmt.Printf("%-4d %-18s %-8g %-9s %-11s %-10s %-11s\n",
			i+1, n.ID, n.Berat, namaLayanan(n.Layanan),
			rupiah(n.Biaya), rupiah(n.Diskon), rupiah(n.Total))
	}
}

// Langkah 12: rekap akhir
func rekap(jumlahPelanggan int, totalBerat, totalPendapatan float64) {
	fmt.Println("\n============== REKAPITULASI ==============")
	fmt.Printf("Jumlah pelanggan : %d\n", jumlahPelanggan)
	fmt.Printf("Total berat      : %g kg\n", totalBerat)
	fmt.Printf("Total pendapatan : %s\n", rupiah(totalPendapatan))
	fmt.Println("==========================================")
}

// Langkah 13: cari nota berdasarkan ID
func cariNota(daftar []Nota) {
	for {
		fmt.Print("\nCari nota (ketik ID, atau x untuk keluar): ")
		cariID := baca()
		if strings.EqualFold(cariID, "x") {
			return
		}
		ketemu := false
		for _, n := range daftar {
			if strings.EqualFold(n.ID, cariID) {
				cetakNota(n)
				ketemu = true
			}
		}
		if !ketemu {
			fmt.Println("Nota tidak ditemukan")
		}
	}
}

func main() {
	// Langkah 1: persiapan
	var daftar []Nota // menyimpan semua nota
	totalBerat := 0.0
	totalPendapatan := 0.0

	fmt.Println("=== SISTEM PERHITUNGAN BIAYA LAUNDRY ===")

	for {
		nama := bacaNama()
		id := buatID(daftar, nama)
		berat := bacaBerat()
		layanan := bacaLayanan()
		biaya, diskon, total := hitung(berat, layanan)

		nota := Nota{
			ID:      id,
			Nama:    nama,
			Berat:   berat,
			Layanan: layanan,
			Biaya:   biaya,
			Diskon:  diskon,
			Total:   total,
		}
		cetakNota(nota)

		// Langkah 9: simpan nota + update rekap
		daftar = append(daftar, nota)
		totalBerat += berat
		totalPendapatan += total

		if !tanyaLanjut() {
			break
		}
	}

	daftarNota(daftar)
	rekap(len(daftar), totalBerat, totalPendapatan)
	cariNota(daftar)
	fmt.Println("\nTerima kasih. Program selesai.")
}
