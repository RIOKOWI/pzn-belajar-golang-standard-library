package main

import (
	"fmt"
	"reflect"
)
// anggap saja kita tidak tahu type dan fieldnya
type Uwong struct {
	Name string `required:"true" max:"10"` // structTag, wajib di isi max 10 char string
}
// anggap saja kita tidak tahu type dan fieldnya
type Edan struct {
	Name, Address, Oke string `required:"true" max:"10"` // structTag, wajib di isi max 10 char string
}

func bacaField (value any){
	var valueType = reflect.TypeOf(value); // mengambil tipe data dari value yang dikirim
	fmt.Println("Jenis Type: ", valueType.Name()); // melihat Nama type nya
	for i := 0; i < valueType.NumField(); i++ { // iterasi dengan jumlah field berdasarkan type
		var structField = valueType.Field(i); // melihat nama field sesuai dengan data perulngan
		fmt.Println(structField.Name, "Jenis Field: ", structField.Type); // menampilkan nama object beserta tipe data field
		fmt.Println("Wajib:", structField.Tag.Get("required")); // mau lihat required nya apa
		fmt.Println("Berapa Char:", structField.Tag.Get("max")); // mau lihat max nya berapa 
		
	}
}

// membuat func Validasi
func isValid (value any) (result bool) { // dengan return boolean
	result = true // kondisi awal result true
	t := reflect.TypeOf(value); // ambil type dari value yang dikirim
	for i := 0; i < t.NumField(); i++ { // iterasi dengan jumlah field berdasarkan type
		f := t.Field(i) // ambil data field
		if f.Tag.Get("required") == "true" { // cek jika structTag nya required true
			data := reflect.ValueOf(value).Field(i).Interface() // ambll data value dari field 
			result = data != ""; // jika kosong 
			if result == false { // kembalikan false
				return result // kembalikan hasilnya
			}
		}
	}
	return result
}

func main() {
	bacaField(Uwong{"Rio"});
	bacaField(Edan{"Don", "", ""});

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run reflect.go
	// Jenis Type:  Uwong
	// Name Jenis Field:  string
	// Wajib: true
	// Berapa Char: 10
	// Jenis Type:  Edan
	// Name Jenis Field:  string
	// Wajib: true
	// Berapa Char: 10
	// Address Jenis Field:  string
	// Wajib: true
	// Berapa Char: 10
	// Oke Jenis Field:  string
	// Wajib: true
	// Berapa Char: 10


	test := Edan{
		Name: "Hau",
		Address: "Cok",
		Oke: "Eko",
	}
	fmt.Println(isValid(test)); // kalo 1 object saja tidak di isi/kosong return nya false
}