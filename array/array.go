package main

import "fmt"

func main() {
	var angka [3]int = [3]int{10, 20, 30}
	fmt.Println("Array:", angka)
	//menghitung panjang array
	// panjang := len(angka)
	// fmt.Println("Panjang array:", panjang)

	//range di gunakan untuk iterasi
	// for i, v := range angka {
	// 	fmt.Printf("Elemen ke-%d: %d\n", i, v)
	// }

	//index(arr[i ]) di gunakan untuk mengakses elemen array
	// fmt.Println("Elemen pertama:", angka[0])

	//== digunakan untuk membandingkan nilai
	// if angka[0] == angka[1] {
	// 	fmt.Println("Elemen 1 dan 2 sama")
	// } else {
	// 	fmt.Println("Elemen 1 dan 2 berbeda")
	// }

	//!= digunakan untuk membandingkan nilai
	if angka[0] != angka[1] {
		fmt.Println("Elemen 1 dan 2 tidak sama")
	} else {
		fmt.Println("Elemen 1 dan 2 sama")
	}
}
