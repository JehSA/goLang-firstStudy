package structs

type Pessoa struct {
	Nome  string
	Idade int
}

func (p Pessoa) Saudacao() string {
	p.Idade++
	return "Olá, meu nome é " + p.Nome + " !!!!"
}

func (p *Pessoa) FazerAniversario() {
	p.Idade++
}

type Endereco struct {
	Rua    string
	Cidade string
	Estado string
}

// Embedding da struct Pessoa dentro da struct Cliente
type Cliente struct {
	Pessoa
	Endereco Endereco
}
