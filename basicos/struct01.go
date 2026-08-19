package main

import "fmt"

type Atleta struct {
	nome   string
	idade  int
	altura float64
	peso   float64
	sexo   string
}

func main() {

	george := Atleta{
		nome:   "George Terra de Sol",
		idade:  30,
		altura: 1.50,
		peso:   30.5,
		sexo:   "masculino",
	}

	maria := Atleta{
		nome:   "Maria Dragão",
		idade:  30,
		altura: 1.68,
		peso:   56,
		sexo:   "feminino",
	}
	fmt.Printf("George: %+v\n", george)
	fmt.Printf("Maria: %+v\n", maria)
}
