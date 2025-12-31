package controle

import (
	"fmt"
	"math/rand"
)

func Executar() {
	fmt.Println("Estruturas de Controle...")

	numeroAleatorio := rand.Intn(10)

	if numeroAleatorio < 5 {
		fmt.Printf("O número %d é menor que 5\n", numeroAleatorio)
	} else {
		fmt.Printf("O número %d é maior ou igual a 5\n", numeroAleatorio)
	}

	switch numeroAleatorio {
	case 0:
		fmt.Println("Número é zero")
	case 1, 2, 3:
		fmt.Println("Número é pequeno")
	case 4, 5, 6:
		fmt.Println("Número é médio")
	default:
		fmt.Println("Número é grande")
	}

	for i := 0; i < 5; i++ {
		fmt.Printf("Iteração %d\n", i)
	}
}
