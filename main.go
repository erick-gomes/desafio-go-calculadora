package main

import (
	calculadora "desafio-go-calculadora/utils"
	"fmt"
)

func main() {
	var number1 int
	var number2 int
	fmt.Print("Digite o primeiro número: ")
	fmt.Scanln(&number1)
	fmt.Print("Digite o segundo número: ")
	fmt.Scanln(&number2)
	respostaSoma := calculadora.Somar(number1, number2)
	respostaSub := calculadora.Subtrair(number1, number2)
	respostaMult := calculadora.Multiplicar(number1, number2)
	respostaDiv := calculadora.Dividir(number1, number2)

	fmt.Printf("Soma: %d\n", respostaSoma)
	fmt.Printf("Subtrair: %d\n", respostaSub)
	fmt.Printf("Multiplicar: %d\n", respostaMult)
	fmt.Printf("Dividir: %d\n", respostaDiv)
}
