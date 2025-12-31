package tipos

import "fmt"

func Executar() {
	fmt.Println("Tipos Básicos...")

	var valorPadrao uint64
	fmt.Printf("Valor %d\n", valorPadrao)

	var i1 = 1000
	fmt.Printf("Valor: %d\n", i1)

	i2 := 200
	fmt.Printf("Valor: %d\n", i2)

	var f1 float64 = 10.77
	fmt.Printf("Valor: %.2f\n", f1)

	f2 := 11.99
	fmt.Printf("Valor: %.2f\n", f2)

	b1 := true
	fmt.Printf("Valor: %t\n", b1)

	var s1 string = "Texto"
	fmt.Printf("Valor: %s\n", s1)

	s2 := "Texto2"
	fmt.Printf("Valor: %s\n", s2)

	// Tipos das variáveis
	fmt.Printf("Tipo da variável i1: %T\n", i1)
	fmt.Printf("Tipo da variável f1: %T\n", f1)
	fmt.Printf("Tipo da variável b1: %T\n", b1)
	fmt.Printf("Tipo da variável s1: %T\n", s1)
}
