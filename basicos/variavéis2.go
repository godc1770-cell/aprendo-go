package main

import (
	f "fmt"
	r "reflect"
)

func Variaveis2() {
	f.Println("TIpo de variavéis")

	nome := "Stark"
	f.Println("Tipo de variavél nome", r.TypeOf(nome))
	idade := 24
	f.Println("Tipo variavél idade", r.TypeOf(idade))
	eMaior := true
	f.Println("Tipo de variavél eMaior", r.TypeOf(eMaior))
	peso := 78.5
	f.Println("Tipo de variavél peso", r.TypeOf(peso))
}
