package main

import (
	"errors"
	"fmt"
)

var ( // biasanya yang di lakukan oleh orang orang
	ValdationError = errors.New("Validation error"); // tinggal di pake tiap variabel error
	NotFound = errors.New("Not Found error");
)

func GetById(id string) error {
	if id == "" { // jika id kosong 
		return ValdationError // return validation error
	} 
	
	if id != "rio" {// jika id bukan rio 
		return NotFound// return notfound error
	}

	return nil;
}

func main() {
	err := GetById("rio"); // call func
	if err != nil { // cek jika error nya ada tidak nil/nihil
		if errors.Is(err, ValdationError){ // jika error dari func Validarion error
			fmt.Println("Validation Error") // tampilkan pesan
		} else if errors.Is(err, NotFound){ // jika error dari func not found error
			fmt.Println("NotFound Error")// tampilkan pesan
		} else {
			fmt.Println("Unkown Error")// tampilkan pesan
		}
	}
	

}