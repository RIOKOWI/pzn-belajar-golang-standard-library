package main

import (
	"container/list"
	"fmt"
)

func main() {
	data := list.New() // buat container list/linked list kosong
	data.PushBack("Rio") // push data value dari belakang
	data.PushBack("Achyar") // push data value dari belakang
	data.PushBack("Bob") // push data value dari belakang

	for e := data.Front(); e != nil; e = e.Next()  { // perulangan e = ambil data dari depan; jika e tidak kosong; lanjut ambil data selanjutnya sampai habis
		fmt.Println(e.Value); // tampilkan data nya
	}

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run container-list.go                      
	// Rio                         
	// Achyar
	// Bob

	var head = data.Front(); // lihat head pertama
	var nextData = head.Next().Next(); // seterusnya sampai data nya nil
	fmt.Println(head.Value);
	fmt.Println(nextData.Value);
	// Rio
	// Bob



}