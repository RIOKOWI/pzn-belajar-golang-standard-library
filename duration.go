package main

import (
	"fmt"
	"time"
)

func main() {
	d1 := 60 * time.Second; // 60 second
	d2 := 3 * time.Millisecond; // 3 milis second
	d3 := d1 - d2; // 60s - 3ms = 59.997s
	fmt.Println(d3);
	fmt.Printf("time : %d", d3);

	// PS C:\Users\owi\pzn-belajar-golang-standard-library> go run duration.go                            
	// 59.997s                               
	// time : 59997000000
	
}