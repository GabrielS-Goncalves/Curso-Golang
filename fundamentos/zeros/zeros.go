package main

import "fmt"

func main() {
	// Esse são os valores zerados de cada tipo
	var a int // retorna 0
	var b float32 // retorna 0
	var c bool // retorna false
	var d string // retorna uma string vazia ou ""
	var e *int // retorna nil, pois é um ponteiro para outra variável

	fmt.Printf("%v %v %v %q %v \n", a, b, c, d, e)
}
