package main

import "fmt"

func main() {
	x := 10
	px := &x

	fmt.Println("Valor de x:", x)
	fmt.Println("Endereço de x:", px)
	fmt.Println("Endereço de x:", &x)
	fmt.Println("Endereço de x:", *px) // Desrreferenciação de um ponteiro, pegando o valor armazenado no endereço
}
