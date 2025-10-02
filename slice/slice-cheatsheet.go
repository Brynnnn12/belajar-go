// CHEAT SHEET: SLICE DI GO
// ========================

package main

import "fmt"

func main() {
	fmt.Println("🚀 SLICE CHEAT SHEET GO")
	fmt.Println("========================")

	// 📝 1. DEKLARASI SLICE
	fmt.Println("\n📝 1. CARA MEMBUAT SLICE:")

	// Cara 1: Langsung dengan data
	slice1 := []int{1, 2, 3}

	// Cara 2: Dengan make()
	slice2 := make([]int, 3)    // panjang 3, nilai default 0
	slice3 := make([]int, 3, 5) // panjang 3, kapasitas 5

	// Cara 3: Slice kosong
	var slice4 []int

	fmt.Printf("slice1: %v\n", slice1)
	fmt.Printf("slice2: %v\n", slice2)
	fmt.Printf("slice3: %v (cap: %d)\n", slice3, cap(slice3))
	fmt.Printf("slice4: %v (nil: %t)\n", slice4, slice4 == nil)

	// 🔢 2. OPERASI DASAR
	fmt.Println("\n🔢 2. OPERASI DASAR:")

	data := []int{10, 20, 30}
	fmt.Printf("Data awal: %v\n", data)
	fmt.Printf("Panjang: %d, Kapasitas: %d\n", len(data), cap(data))
	fmt.Printf("Elemen pertama: %d\n", data[0])
	fmt.Printf("Elemen terakhir: %d\n", data[len(data)-1])

	// ➕ 3. MENAMBAH ELEMEN
	fmt.Println("\n➕ 3. MENAMBAH ELEMEN:")

	data = append(data, 40)     // tambah 1 elemen
	data = append(data, 50, 60) // tambah beberapa elemen
	fmt.Printf("Setelah append: %v\n", data)

	// Gabung 2 slice
	slice_lain := []int{70, 80}
	data = append(data, slice_lain...) // ... untuk spread
	fmt.Printf("Setelah gabung: %v\n", data)

	// ✂️ 4. MEMOTONG SLICE
	fmt.Println("\n✂️ 4. MEMOTONG SLICE:")

	fmt.Printf("Original: %v\n", data)
	fmt.Printf("data[1:4]: %v\n", data[1:4]) // index 1,2,3
	fmt.Printf("data[:3]: %v\n", data[:3])   // dari awal sampai index 2
	fmt.Printf("data[3:]: %v\n", data[3:])   // dari index 3 sampai akhir
	fmt.Printf("data[:]: %v\n", data[:])     // seluruh slice

	// 🔄 5. LOOPING
	fmt.Println("\n🔄 5. LOOPING:")

	buah := []string{"apel", "jeruk", "mangga"}

	// Dengan range (recommended)
	for i, nama := range buah {
		fmt.Printf("Index %d: %s\n", i, nama)
	}

	// Hanya nilai (tanpa index)
	fmt.Println("Hanya nilai:")
	for _, nama := range buah {
		fmt.Printf("- %s\n", nama)
	}

	// 📋 6. TIPS PENTING
	fmt.Println("\n📋 6. TIPS PENTING:")
	fmt.Println("✅ Slice bisa nil, array tidak bisa")
	fmt.Println("✅ Slice ukurannya dinamis, array tetap")
	fmt.Println("✅ Append bisa mengubah kapasitas otomatis")
	fmt.Println("✅ Slice yang dipotong dari array/slice lain berbagi memory")
	fmt.Println("✅ Gunakan make() jika tahu ukuran awal")
	fmt.Println("✅ Gunakan copy() untuk duplikasi independen")

	// 🚨 7. GOTCHA/PERANGKAP
	fmt.Println("\n🚨 7. HATI-HATI:")

	// Contoh shared memory
	original := []int{1, 2, 3, 4, 5}
	potong := original[1:3] // [2, 3]

	fmt.Printf("Original: %v\n", original)
	fmt.Printf("Potong: %v\n", potong)

	potong[0] = 999 // Ubah slice potong
	fmt.Printf("Setelah ubah potong[0] = 999:\n")
	fmt.Printf("Original: %v (ikut berubah!)\n", original)
	fmt.Printf("Potong: %v\n", potong)

	fmt.Println("\n🎯 Kesimpulan: SLICE itu seperti 'view' yang fleksibel ke data array!")
}
