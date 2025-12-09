package main

import "fmt"

func main() {
	var names [3]string

	names[0] = "Ghifari"
	names[1] = "Bima"
	names[2] = "Khadafi"

	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])
	
	var values = [...]int{
		70,
		80,
		90,
		100,
	}
	
	fmt.Println(values)
	fmt.Println(values[0])
	fmt.Println(values[1])
	fmt.Println(values[2])
	fmt.Println(values[3])
}