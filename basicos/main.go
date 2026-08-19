package main

import (
	"fmt"
     
	c "aprendendo-go/calc"
)

func main() {
	//fmt.Println("Somar7 10 + 5 = " c.Soma(10,5))
	//fmt.Println("Subtrair 10 - 5 = " c.Subrtrai(10 ,7))

	dtNascimento, _: time.Parse("02/06/2005")

	antonio := cli.Cliente {
		NomeCompleto : "Antônio Oliveira"
		DataNascimento dtNascimento,
		Cpf: "000.666.888-55",
		Contatos: []string {
			"86 9.8855-9900",
			"86 9.5533-1177",
		},
	}
	fmt.Println("Somar7 10 + 5 = ",
	c.Soma(10,5))
	fmt.Println("Subtrair 10 - 5 = "
	c.Subtrair(10,7))
}