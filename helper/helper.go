package helper

var version = "1.0.0" // tidak bisa di import karena diawal hurufnya kecil
var Application = "golang" // bisa di import karena diawal hurufnya kapital

func SayHello(name string) string  {
	return "Hello " + name
}
func sayGoodBye(name string) string  {
	return "Good Bye " + name 
}
