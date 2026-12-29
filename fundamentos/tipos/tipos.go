package main

import (
	"fmt"
	"math"
	"reflect"
)

func main() {
	// Números interos
	fmt.Println(1, 2, 1000)
	fmt.Println("Literal inteiro é", reflect.TypeOf(32000))

	// Sem sinal (só positivos)... uint8 uint16 uint32 uint64
	var b byte = 255 // byte é um alias para uint8
	fmt.Println("O byte é", reflect.TypeOf(b))

	// Com sinal (positivos e negativos)... int8 int16 int32 int64
	i1 := math.MaxInt64
	fmt.Println("Máximos do int:", i1)
	fmt.Println("Tipo do int:", reflect.TypeOf(i1))

	var i2 rune = 'a' // rune é um alias para valor na tabela Unicode (int32)
	fmt.Println("O tipo do rune é:", reflect.TypeOf(i2))
	fmt.Println("O valor do rune é:", i2)

	// Números reais (positivos e negativos)... float32 e float64
	var x float32 = 49.99
	fmt.Println("O tipo de x é:", reflect.TypeOf(x))
	fmt.Println("O tipo do literal 49.99 é:", reflect.TypeOf(49.99)) //float64
	fmt.Println("O valor de x é:", x)

	// Booleanos
	var bo bool = true // somente (true ou false)
	fmt.Println("O tipo de bo é:", reflect.TypeOf(bo))
	fmt.Println(!bo)

	// String
	var str string = "Olá, meu nome é Gabriel" // somente usando "" ou ``
	fmt.Println("O tipo do str é:", reflect.TypeOf(str))
	fmt.Println(str + "!")
	fmt.Println("Quantidade de caracteres o str tem é:", len(str))

	// String multiplo
	var str2 string = `
	Olá,
	meu
	nome
	é
	Gabriel
	`
	fmt.Println("O tamanho do str2 é:", len(str2))
	fmt.Println(str2)
}
