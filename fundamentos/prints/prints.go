package main

import "fmt"

func main() {
	fmt.Print("Um")
	fmt.Print(" Dois")
	fmt.Println(" Olá")

	fmt.Println("Linha")
	fmt.Println("Nova")

	x := 3.141516
	// fmt.Println("O valor de x é" + x)

	xs := fmt.Sprint(x)
	fmt.Println("O valor de x é " + xs)
	fmt.Println("O valor de x é", x)

	fmt.Printf("O valor de x é %.2f \n", x)

	a, b, c, d := 1, 1.9999, false, "opa"
	fmt.Printf("%d %f %.1f %t %s \n", a, b, b, c, d)
	fmt.Printf("%v %v %v %v \n", a, b, c, d)
	/*
	%d - Formatação para inteiros
	%f - Formatação para reais
	%.1f - Formatação para reais com uma casa decimal depois da virgola
	%t - Formatação para booleanos
	%s - Formatação para strings
	%v - Formatação para tipos gerais
	*/
}
