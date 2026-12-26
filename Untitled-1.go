package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)


type Bahan struct {
	Nama   string
	Satuan string
	Stok   float64
	Harga  float64 // harga per satuan
}

type ItemResep struct {
	IdxBahan int     // posisi bahan di daftar bahan
	Jumlah   float64 // jumlah bahan untuk 1 unit produk
}

type Produk struct {
	Nama      string
	HargaJual float64
	Tenaga    float64 // biaya tenaga kerja per unit
	Overhead  float64 // listrik, gas, kemasan, dll per unit
	Resep     []ItemResep
}

var (
	daftarBahan  []Bahan
	daftarProduk []Produk
	pembaca      = bufio.NewReader(os.Stdin)
)

func baca(pesan string) string {
	fmt.Print(pesan)
	teks, err := pembaca.ReadString('\n')
	if err != nil && teks == "" {
		fmt.Println("\nInput berakhir. Selesai.")
		os.Exit(0)
	}
	return strings.TrimSpace(teks)
}

func bacaAngka(pesan string) float64 {
	for {
		s := strings.Replace(baca(pesan), ",", ".", 1)
		n, err := strconv.ParseFloat(s, 64)
		if err == nil && n >= 0 {
			return n
		}
		fmt.Println("Error: masukkan angka yang valid (tidak negatif).")
	}
}

func rp(n float64) string {
	negatif := n < 0
	if negatif {
		n = -n
	}
	s := strconv.FormatInt(int64(n+0.5), 10)
	hasil := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			hasil += "."
		}
		hasil += string(c)
	}
	if negatif {
		return "-Rp" + hasil
	}
	return "Rp" + hasil
}

func angka(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}


func tambahBahan() {
	var b Bahan
	b.Nama = baca("Nama bahan: ")
	if b.Nama == "" {
		fmt.Println("Error: nama bahan tidak boleh kosong.")
		return
	}
	b.Satuan = baca("Satuan (kg/liter/butir/...): ")
	b.Stok = bacaAngka("Stok saat ini: ")
	b.Harga = bacaAngka("Harga per satuan (Rp): ")
	daftarBahan = append(daftarBahan, b)
	fmt.Println("Bahan berhasil ditambahkan.")
}

func lihatStok() {
	if len(daftarBahan) == 0 {
		fmt.Println("Belum ada bahan baku.")
		return
	}
	total := 0.0
	fmt.Printf("\n%-3s %-20s %-12s %-14s %s\n", "No", "Bahan", "Stok", "Harga/satuan", "Nilai stok")
	for i, b := range daftarBahan {
		nilai := b.Stok * b.Harga
		total += nilai
		fmt.Printf("%-3d %-20s %-12s %-14s %s\n", i+1, b.Nama, angka(b.Stok)+" "+b.Satuan, rp(b.Harga), rp(nilai))
	}
	fmt.Println("Total nilai persediaan:", rp(total))
}

func tambahStok() {
	if len(daftarBahan) == 0 {
		fmt.Println("Belum ada bahan baku.")
		return
	}
	lihatStok()
	i := pilihBahan()
	if i < 0 {
		return
	}
	tambah := bacaAngka("Jumlah stok yang ditambahkan: ")
	daftarBahan[i].Stok += tambah
	fmt.Println("Stok baru:", angka(daftarBahan[i].Stok), daftarBahan[i].Satuan)
}

func pilihBahan() int {
	n, err := strconv.Atoi(baca("Pilih nomor bahan: "))
	if err != nil || n < 1 || n > len(daftarBahan) {
		fmt.Println("Error: nomor bahan tidak valid.")
		return -1
	}
	return n - 1
}

func tambahProduk() {
	if len(daftarBahan) == 0 {
		fmt.Println("Isi data bahan baku terlebih dahulu (menu 1).")
		return
	}
	var p Produk
	p.Nama = baca("Nama produk: ")
	if p.Nama == "" {
		fmt.Println("Error: nama produk tidak boleh kosong.")
		return
	}
	p.HargaJual = bacaAngka("Harga jual per unit (Rp): ")
	p.Tenaga = bacaAngka("Biaya tenaga kerja per unit (Rp): ")
	p.Overhead = bacaAngka("Biaya overhead per unit (Rp): ")

	tambahLagi := "y"
	for tambahLagi == "y" {
		lihatStok()
		i := pilihBahan()
		if i >= 0 {
			jml := bacaAngka(fmt.Sprintf("Jumlah %s untuk 1 unit %s (%s): ", daftarBahan[i].Nama, p.Nama, daftarBahan[i].Satuan))
			p.Resep = append(p.Resep, ItemResep{IdxBahan: i, Jumlah: jml})
		}
		tambahLagi = baca("Tambah bahan lain ke resep? (y/n): ")
	}
	daftarProduk = append(daftarProduk, p)
	fmt.Println("Produk berhasil ditambahkan.")
}

func pilihProduk() int {
	if len(daftarProduk) == 0 {
		fmt.Println("Belum ada produk. Tambahkan dulu (menu 3).")
		return -1
	}
	fmt.Println()
	for i, p := range daftarProduk {
		fmt.Printf("%d. %s (harga jual %s)\n", i+1, p.Nama, rp(p.HargaJual))
	}
	n, err := strconv.Atoi(baca("Pilih nomor produk: "))
	if err != nil || n < 1 || n > len(daftarProduk) {
		fmt.Println("Error: nomor produk tidak valid.")
		return -1
	}
	return n - 1
}

func hitungKebutuhan() {
	ip := pilihProduk()
	if ip < 0 {
		return
	}
	p := daftarProduk[ip]
	qty := bacaAngka("Target produksi (unit): ")

	fmt.Printf("\nKebutuhan bahan untuk %s %s:\n", angka(qty), p.Nama)
	fmt.Printf("%-20s %-14s %-12s %-14s %s\n", "Bahan", "Dibutuhkan", "Stok", "Kurang", "Biaya")
	adaKurang := false
	biayaBeli := 0.0
	for _, r := range p.Resep {
		b := daftarBahan[r.IdxBahan]
		butuh := r.Jumlah * qty
		kurang := math.Max(0, butuh-b.Stok)
		if kurang > 0 {
			adaKurang = true
			biayaBeli += kurang * b.Harga
		}
		fmt.Printf("%-20s %-14s %-12s %-14s %s\n", b.Nama, angka(butuh)+" "+b.Satuan, angka(b.Stok), angka(kurang), rp(butuh*b.Harga))
	}
	if adaKurang {
		fmt.Println("Stok belum cukup. Perkiraan biaya membeli kekurangan:", rp(biayaBeli))
	} else {
		fmt.Println("Stok cukup untuk target produksi ini.")
	}
}

func kapasitasMaks(p Produk) (float64, string) {
	maks := math.Inf(1)
	pembatas := "-"
	for _, r := range p.Resep {
		if r.Jumlah <= 0 {
			continue
		}
		b := daftarBahan[r.IdxBahan]
		k := math.Floor(b.Stok/r.Jumlah + 1e-9)
		if k < maks {
			maks = k
			pembatas = b.Nama
		}
	}
	if math.IsInf(maks, 1) {
		return 0, "-"
	}
	return maks, pembatas
}

func hitungKapasitas() {
	if len(daftarProduk) == 0 {
		fmt.Println("Belum ada produk. Tambahkan dulu (menu 3).")
		return
	}
	fmt.Printf("\n%-22s %-18s %s\n", "Produk", "Maks produksi", "Bahan pembatas")
	for _, p := range daftarProduk {
		k, pembatas := kapasitasMaks(p)
		fmt.Printf("%-22s %-18s %s\n", p.Nama, angka(k)+" unit", pembatas)
	}
}

func hitungBiayaLaba() {
	ip := pilihProduk()
	if ip < 0 {
		return
	}
	p := daftarProduk[ip]
	qty := bacaAngka("Jumlah produksi (unit): ")
	if qty == 0 {
		fmt.Println("Error: jumlah produksi harus lebih dari nol.")
		return
	}

	biayaBahan := 0.0
	for _, r := range p.Resep {
		biayaBahan += r.Jumlah * qty * daftarBahan[r.IdxBahan].Harga
	}
	biayaTenaga := p.Tenaga * qty
	biayaOverhead := p.Overhead * qty
	totalBiaya := biayaBahan + biayaTenaga + biayaOverhead
	hpp := totalBiaya / qty
	pendapatan := p.HargaJual * qty
	laba := pendapatan - totalBiaya
	margin := 0.0
	if pendapatan > 0 {
		margin = laba / pendapatan * 100
	}

	fmt.Printf("\nPerhitungan %s x %s unit\n", p.Nama, angka(qty))
	fmt.Println("Biaya bahan baku   :", rp(biayaBahan))
	fmt.Println("Biaya tenaga kerja :", rp(biayaTenaga))
	fmt.Println("Biaya overhead     :", rp(biayaOverhead))
	fmt.Println("Total biaya        :", rp(totalBiaya))
	fmt.Println("HPP per unit       :", rp(hpp))
	fmt.Println("Pendapatan         :", rp(pendapatan))
	fmt.Println("Laba               :", rp(laba))
	fmt.Printf("Margin laba        : %.1f%%\n", margin)
	if laba < 0 {
		fmt.Println("Peringatan: harga jual lebih rendah dari biaya produksi (rugi).")
	}
}

func muatContoh() {
	daftarBahan = []Bahan{
		{"Tepung terigu", "kg", 25, 12000},
		{"Gula pasir", "kg", 8, 16000},
		{"Mentega", "kg", 4, 55000},
		{"Telur", "butir", 60, 2200},
	}
	daftarProduk = []Produk{
		{"Roti manis", 5000, 800, 400, []ItemResep{{0, 0.05}, {1, 0.01}, {2, 0.01}, {3, 0.25}}},
		{"Bolu gulung", 45000, 5000, 2000, []ItemResep{{0, 0.3}, {1, 0.2}, {2, 0.15}, {3, 6}}},
	}
	fmt.Println("Data contoh dimuat (4 bahan, 2 produk).")
}


func main() {
	var jawab, pilihan string

	jawab = "n"

	for jawab != "y" {
		fmt.Println("\n=== PENGELOLAAN PRODUKSI & PERSEDIAAN BAHAN BAKU UMKM ===")
		fmt.Println("1. Tambah bahan baku")
		fmt.Println("2. Lihat stok bahan baku")
		fmt.Println("3. Tambah produk dan resep")
		fmt.Println("4. Hitung kebutuhan bahan baku")
		fmt.Println("5. Hitung kapasitas produksi")
		fmt.Println("6. Hitung biaya produksi dan keuntungan")
		fmt.Println("7. Tambah stok bahan baku")
		fmt.Println("8. Muat data contoh")
		pilihan = baca("Masukkan pilihan (1-8): ")

		if pilihan == "1" {
			tambahBahan()
		} else if pilihan == "2" {
			lihatStok()
		} else if pilihan == "3" {
			tambahProduk()
		} else if pilihan == "4" {
			hitungKebutuhan()
		} else if pilihan == "5" {
			hitungKapasitas()
		} else if pilihan == "6" {
			hitungBiayaLaba()
		} else if pilihan == "7" {
			tambahStok()
		} else if pilihan == "8" {
			muatContoh()
		} else {
			fmt.Println("Pilihan tidak valid.")
		}

		jawab = strings.ToLower(baca("\nKeluar dari program? (y/n): "))
	}

	fmt.Println("Selesai.")
}