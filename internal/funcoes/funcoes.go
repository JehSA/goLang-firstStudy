package funcoes

import "fmt"

func Executar() {
	fmt.Println("Funções...")

	r1 := somar(3, 4)
	r2 := somar(10, 15)
	fmt.Println("Resultado 1:", r1)
	fmt.Println("Resultado 2:", r2)

	q, r := dividirComResto(10, 3)
	fmt.Println("Quociente:", q)
	fmt.Println("Resto:", r)

	resultado, err := dividir(10, 2)
	if err != nil {
		fmt.Println("Erro ao dividir:", err)
	} else {
		fmt.Println("Resultado da divisão:", resultado)
	}
}

func somar(a int, b int) int {
	return a + b
}

func dividirComResto(a int, b int) (int, int) {
	quociente := a / b
	resto := a % b
	return quociente, resto
}

func dividir(a float64, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero não é permitida")
	}
	return a / b, nil
}
