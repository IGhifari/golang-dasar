package main


import "fmt"


type Man struct{
	Name string
}

func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}

func main()  {
	ghifari := Man{"Ghifari"}
	ghifari.Married()
	fmt.Println(ghifari.Name)
}