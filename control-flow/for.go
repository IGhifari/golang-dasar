package main

import "fmt"

func main() {
	// counter := 1

	// for counter <= 10 {
	// 	fmt.Println("Perulangan ke", counter)
	// 	counter++
	// }
	
	//For dengan Statement
	for counter :=1; counter <= 10; counter++ {
		fmt.Println("Perulangan ke", counter)
	}

	fmt.Println("Selesai")

	//For Range
	names := []string{
		"Ghifari",
		"Bima",
		"Khadafi",
	}

	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}
	//Kalo butuh index
	for index, name := range names{
		fmt.Println("Index", index, "Name", name)
	}
	//Kalo tidak butuh index
	for _, name := range names{
		fmt.Println(name)
	}
}