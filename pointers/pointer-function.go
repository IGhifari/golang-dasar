package main 


import "fmt"


type Address struct {
	City, Province, Country string
}

func ChangeAddressToIndonesia(adderess *Address)  {
	adderess.Country = "Indonesia"
}

func main()  {
	var address Address = Address{}
	ChangeAddressToIndonesia(&address)
	fmt.Println(address)
}