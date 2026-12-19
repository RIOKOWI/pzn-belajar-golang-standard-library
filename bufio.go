package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func main() {
	input := strings.NewReader("2027 will go rich\nwallahi amin\n") // input string
	
	reader := bufio.NewReader(input); // proses inputan pake pack bufio

	for {
		line, _, err := reader.ReadLine(); // baca baris [] terus sampai
		if err == io.EOF { // muncul error end of file
			break // baru berhentiin perulangan
		}
		fmt.Println(string(line)); // tampilkan inputan nya dalam bentuk string 
	}

}