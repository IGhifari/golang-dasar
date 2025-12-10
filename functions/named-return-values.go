package main

import "fmt"

func getCompleteName() (firstName, middleName, lastName string) {
	firstName = "Ghifari"
	middleName = "Bima"
	lastName = "Khadafi"

	return firstName, middleName, lastName
}

func main() {
	a, b, c := getCompleteName()
	fmt.Println(a, b, c)
}