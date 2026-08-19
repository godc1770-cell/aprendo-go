package main

import "fmt"

func main() {

	//array: =  [10]int {}
	//slice: = []int {}
	maps := map[string]int{
		"João":    20,
		"Antonia": 22,
		"George":  19,
	}

	fmt.Printf("George tem %d anos\n", maps["George"])
	fmt.Printf("Tamanho do  Map´%d/n", len(maps))
}
