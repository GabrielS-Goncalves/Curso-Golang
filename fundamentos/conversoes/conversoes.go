package main

import (
	"fmt"
	"strconv"
)

func main() {
	// conversão int para float64
	x := 2.4
	y := 2
	fmt.Println(x / float64(y))

	nota := 6.9
	notaFinal := int(nota)
	fmt.Println(notaFinal)

	// int para string
	// cuidado, retorna apenas o valor correspondente na tabela Unicode
	// fmt.Println("Número: " + string(97))
	fmt.Println("Número é: " + strconv.Itoa(123))

	// string para int
	num, _ := strconv.Atoi("123")
	fmt.Println(num - 122)
	/*
	essa função retorna dois valores, o inteiro e o err
	como colocamos o _ para o segundo valor ele está sendo ignorado
	pois, sem colocassemos o err em uma váriavel precisariamos obrigatóriamente trata-lo
	*/

	// conversão de bool
	bool, _ := strconv.ParseBool("1")
	if bool {
		fmt.Println("Verdadeiro")
	}
}
