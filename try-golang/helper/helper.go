package helper

import "fmt"

var version = "1.0.0"
var AplicationName = "My Application"

func sayGoodBye(name string) string {
	return "Good Bye " + name
}

func SayHello(name string) string {
	return "Hello " + name
}

func Contoh() {
	sayGoodBye("Andreas")
	fmt.Println(version)
}
