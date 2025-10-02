package main

import "fmt"

func main() {
	fmt.Println("============ SLICE vs ARRAY ============")

	// Array (ukuran tetap)
	var arr [3]int = [3]int{1, 2, 3}
	fmt.Println("Array:", arr, "- Ukuran tetap")

	// Slice (ukuran dinamis)
	var slice []int = []int{1, 2, 3}
	fmt.Println("Slice:", slice, "- Ukuran dinamis")
	fmt.Println()

	fmt.Println("============ SLICE DARI ARRAY ============")

	// Membuat slice dari array
	angka := [5]int{10, 20, 30, 40, 50}
	sliceFromArray := angka[1:4] // ambil index 1,2,3

	fmt.Println("Array asli:", angka)
	fmt.Println("Slice dari array [1:4]:", sliceFromArray)

	// Ubah slice, array ikut berubah (shared memory)
	sliceFromArray[0] = 999
	fmt.Println("Setelah ubah slice:")
	fmt.Println("Array asli:", angka)
	fmt.Println("Slice:", sliceFromArray)
	fmt.Println()

	fmt.Println("============ CAPACITY vs LENGTH ============")

	numbers := []int{1, 2, 3}
	fmt.Printf("Awal - Len: %d, Cap: %d, Data: %v\n", len(numbers), cap(numbers), numbers)

	// Append sampai capacity terlampaui
	numbers = append(numbers, 4)
	fmt.Printf("Append 4 - Len: %d, Cap: %d, Data: %v\n", len(numbers), cap(numbers), numbers)

	numbers = append(numbers, 5, 6, 7, 8)
	fmt.Printf("Append 5,6,7,8 - Len: %d, Cap: %d, Data: %v\n", len(numbers), cap(numbers), numbers)
	fmt.Println()

	fmt.Println("============ SLICE TRICKS ============")

	// 1. Hapus elemen dari slice
	data := []string{"A", "B", "C", "D", "E"}
	fmt.Println("Data awal:", data)

	// Hapus elemen index 2 ("C")
	indexHapus := 2
	data = append(data[:indexHapus], data[indexHapus+1:]...)
	fmt.Println("Setelah hapus index 2:", data)

	// 2. Insert elemen ke slice
	data = []string{"A", "B", "D", "E"} // reset
	fmt.Println("Data awal:", data)

	// Insert "C" di index 2
	indexInsert := 2
	nilaiInsert := "C"
	data = append(data[:indexInsert], append([]string{nilaiInsert}, data[indexInsert:]...)...)
	fmt.Println("Setelah insert 'C' di index 2:", data)
	fmt.Println()

	fmt.Println("============ SLICE OF SLICES ============")

	// 2D slice (slice of slices)
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	fmt.Println("Matrix 2D:")
	for i, row := range matrix {
		fmt.Printf("Baris %d: %v\n", i, row)
	}

	fmt.Println("Elemen matrix[1][2]:", matrix[1][2]) // baris 1, kolom 2
}
