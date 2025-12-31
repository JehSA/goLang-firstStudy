package structs

import "fmt"

func Executar() {
	fmt.Println("Usando Struct...")

	p1 := Pessoa{
		Nome:  "Edmundo",
		Idade: 50,
	}
	fmt.Println(p1.Nome)

	fmt.Println(p1.Saudacao())

	fmt.Println("Idade (antes):", p1.Idade)
	p1.FazerAniversario()
	fmt.Println("Idade (depois):", p1.Idade)

	// Lidando com Structs Aninhadas (Embedding)
	c1 := Cliente{
		Pessoa: Pessoa{
			Nome:  "Alex Cabeção",
			Idade: 30,
		},
		Endereco: Endereco{
			Rua:    "Rua da Glória Eterna, 1999",
			Cidade: "Coritiba",
			Estado: "PR",
		},
	}
	fmt.Println("Cliente:", c1.Nome, " - Idade:", c1.Idade)
	fmt.Println("Endereço:", c1.Endereco.Rua, "-", c1.Endereco.Cidade, "-", c1.Endereco.Estado)
}
