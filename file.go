package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func createNewFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0777) // (namefile, flag/method, permission)

	if err != nil {
		return err
	}
	defer file.Close() // tutup file agar tidak ada memory leak
	file.WriteString(message)
	return nil
}

func readFile(name string) (string, error) { // buat func baca file dengan param nama file return nya string dan error
	file, err := os.OpenFile(name, os.O_RDONLY, 0666); // variabel buat kasih akses baca file
	if err != nil {
		return "", err
	}
	defer file.Close() // tutup file

	reader := bufio.NewReader(file); // baca isi file
	var message string // variabel untuk simpan data isi file
	for {
		line, _, err := reader.ReadLine() // baca terus isi file
		if err == io.EOF { // sampai end of file
			break // baru berhenti
		}
		message += string(line) + "\n" // masukin isi data file nya ke variabel message
	}
	return message, nil
}

func addToFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_RDWR|os.O_APPEND, 0777) // (namefile, flag/method, permission)

	if err != nil {
		return err
	}
	defer file.Close() // tutup file agar tidak ada memory leak
	file.WriteString(message)
	return nil
}

func main() {
	// createNewFile("assets/go.log", "nge test file manip");

	// read, _ := readFile("assets/read.txt") // call function baca dan isi param nama/path file nya
	// fmt.Println(read);
	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run file.go
	// tepak tepok
	// tepak tepok
	// pok pok
	// yak yak

	addToFile("assets/read.txt", "\nrdwr append last line");


}