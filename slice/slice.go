package main

import "fmt"

func main() {
	// ============ BASIC SLICE ============

	// 1. Membuat slice dengan data awal
	var angka []int = []int{10, 20, 30}
	fmt.Println("1. Slice awal:", angka)
	fmt.Println("   Panjang:", len(angka))
	fmt.Println("   Kapasitas:", cap(angka))
	fmt.Println()

	// 2. Membuat slice kosong
	var kosong []int
	fmt.Println("2. Slice kosong:", kosong)
	fmt.Println("   Panjang:", len(kosong))
	fmt.Println("   Nil?", kosong == nil)
	fmt.Println()

	// 3. Membuat slice dengan make()
	buatDenganMake := make([]int, 3, 5) // length=3, capacity=5
	fmt.Println("3. Slice dengan make:", buatDenganMake)
	fmt.Println("   Panjang:", len(buatDenganMake))
	fmt.Println("   Kapasitas:", cap(buatDenganMake))
	fmt.Println()

	// 4. Menambah elemen dengan append()
	angka = append(angka, 40)
	angka = append(angka, 50, 60) // bisa append banyak sekaligus
	fmt.Println("4. Setelah append:", angka)
	fmt.Println("   Panjang:", len(angka))
	fmt.Println("   Kapasitas:", cap(angka))
	fmt.Println()

	// 5. Mengakses elemen
	fmt.Println("5. Elemen pertama:", angka[0])
	fmt.Println("   Elemen terakhir:", angka[len(angka)-1])
	fmt.Println("   Elemen index 2:", angka[2])
	fmt.Println()

	// 6. Slicing (memotong slice)
	potong := angka[1:4] // dari index 1 sampai 3 (4 tidak termasuk)
	fmt.Println("6. Potong [1:4]:", potong)

	awal := angka[:3] // dari awal sampai index 2
	fmt.Println("   Awal [:3]:", awal)

	akhir := angka[3:] // dari index 3 sampai akhir
	fmt.Println("   Akhir [3:]:", akhir)
	fmt.Println()

	// 7. Copy slice
	sumber := []int{100, 200, 300}
	tujuan := make([]int, len(sumber))
	copy(tujuan, sumber)
	fmt.Println("7. Sumber:", sumber)
	fmt.Println("   Tujuan setelah copy:", tujuan)
	fmt.Println()

	// 8. Modifikasi elemen
	angka[0] = 999
	fmt.Println("8. Setelah ubah index 0:", angka)
	fmt.Println()

	// 9. Loop melalui slice
	fmt.Println("9. Loop dengan range:")
	for i, nilai := range angka {
		fmt.Printf("   Index %d: %d\n", i, nilai)
	}
}
