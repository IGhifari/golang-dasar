package main


import "fmt"

type Customer struct{
	Name, Address string
	Age			  int
}

//Struct Method
func (customer Customer) sayHello(name string) {
	fmt.Println("Hello", name, "my name is", customer.Name)
}

func main()  {

	//Struct
	var data Customer

	data.Name = "Ghifari"
	data.Address = "Jakarta"
	data.Age = 19

	fmt.Println(data)

	//Struct Literals 
	dataGhifari :=  Costumer{
		Name: "Ghifari",
		Address: "Jakarta",
		Age: 19,
	}
	fmt.Println(dataGhifari)

	//Struct Literals harus sesuai urutan
	dataBudi := Customer{
		"Budi",
		"Bandung",
		20,
	}
	fmt.Println(dataBudi)

	//Struct Method
	dataBudi.sayHello("Agus")

}