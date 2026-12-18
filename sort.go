package main

import (
	"fmt"
	"sort"
)

// membuat type data struct untuk menyimpan data
type User struct {
	Name string
	Age int
}


type UserSlice []User

func (s UserSlice) Len() int { // implement contract method untuk mengetahui panjang data
	return len(s)
}

func (s UserSlice) Less(i, j int) bool { // implement contract method untuk bandingin 2 elemen dan return true jika elemen i lebih kecil dari j, untuk pengurutan sort dari yang lebih kecil ke besar
	return s[i].Age < s[j].Age
}

func (s UserSlice) Swap(i, j int) { // implemenet contract method untuk menukar nukar value antara 2 index
	s[i], s[j] = s[j], s[i]
}

func main() {
	users := []User{ // memasukkan data nama dan umur
		{"Rio", 20},
		{"Bob", 100},
		{"Mo", 15},
	}

	sort.Sort(UserSlice(users)) // panggil mehod sort yang sudah kita implement contract nya untuk urutin data dari variabel users 

	fmt.Println(users)

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run sort.go
	// [{Mo 15} {Rio 20} {Bob 100}]

}