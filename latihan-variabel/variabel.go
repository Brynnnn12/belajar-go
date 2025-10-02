package main

import "fmt"

func main() {

	//cara lama untuk deklarasi variabel
	var nama string = "John Doe"
	var umur int = 30

	//cara baru untuk deklarasi variabel
	hewan := "kucing"
	nilai := 10

	//const untuk deklarasi variabel yang tidak bisa diubah
	const pi = 3.14
	const name = "John Doe"

	fmt.Println("Pi:", pi)
	fmt.Println("Name:", name)
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Hewan:", hewan)
	fmt.Println("Nilai:", nilai)
}
