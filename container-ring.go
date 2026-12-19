package main

import (
	"container/ring"
	"fmt"
	"strconv"
)

func main() {
	var data = ring.New(5)

	// // kalo manual
	// data.Value = "Value 1";
	// data = data.Next();
	// data.Value = "Value 2";
	// data = data.Next();
	// data.Value = "Value 3";
	// data = data.Next();
	// data.Value = "Value 4";
	// data = data.Next();
	// data.Value = "Value 5";
	// data = data.Next();

	for i := 0; i <= data.Len(); i++{
		data.Value = "Value " + strconv.Itoa(i); // masukin value + integer sesuai dengan pannjang data(5)
		data = data.Next(); // next dan ulangi terus sesuai panjang data(5)
	}

	data.Do(func(value any) {
		fmt.Println(value)
	})


}