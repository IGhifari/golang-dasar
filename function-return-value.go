package main

import "fmt"

func getHello(name string) string {
	hello := "Hello " + name
	return hello
}

func main() {
	result := getHello("Ghifari")
	fmt.Println(result)

	fmt.Println(getHello("Bima"))
}