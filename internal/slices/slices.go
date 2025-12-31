package slices

import "fmt"

func Executar() {
	fmt.Println("Slices...")

	numeros := []int{10, 20, 30, 40, 50}
	fmt.Println("Slice original:", numeros)

	parte := numeros[1:4]
	parte[2] = 4000
	fmt.Println("Slice modificado:", numeros)
	fmt.Println("Parte do slice (índices 1 a 3):", parte)

	numeros = append(numeros, 6, 7)
	fmt.Println("Slice após append:", numeros)

	fmt.Printf("Primeiro elemento: %d\n", numeros[0])
	fmt.Printf("Primeiro elemento de parte: %d\n", parte[0])
	fmt.Printf("Tamanho do slice: %d\n", len(numeros))
	fmt.Printf("Capacidade do slice: %d\n", cap(numeros))

	novosNumeros := make([]int, 5, 10)
	novosNumeros[0] = 1
	fmt.Println("Novos números:", novosNumeros)
	fmt.Println("Primeiro elemento:", novosNumeros[0])
	fmt.Println("Tamanho do novo slice:", len(novosNumeros))
	fmt.Println("Capacidade do novo slice:", cap(novosNumeros))

	for i, numero := range numeros {
		fmt.Printf("Índice %d: %d\n", i, numero)
	}
}
