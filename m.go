package main

import (
	"_024_errors_exercicio/errorMsg"
	"_024_errors_exercicio/operacoes"
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func calcular(o operacoes.Operacao, op string) {
	resultado, err := o.Resultado()
	if err != nil {
		var calcErr errorMsg.CalcError
		if errors.As(err, &calcErr) {
			fmt.Println("Erro ao calcular: ", calcErr.Msg)
			return
		} else {
			fmt.Println("Outro Tipo de erro: ", err)
			return
		}
	}
	fmt.Printf("O resultado da sua %s é igual a %v \n", op, resultado)
}

func main() {
	for {
		fmt.Println("Escolha uma das seguintes operações: ")
		fmt.Println("+, -, /, *, Raiz")
		fmt.Println("Ou digite Sair para sair!")
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		escolhida := scanner.Text()

		if strings.ToLower(escolhida) == "sair" {
			break
		}

		ChooseFunc(escolhida)
	}
}

func calc(calc string) {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Escolha o num1")
	scanner.Scan()
	num1 := scanner.Text()
	num1 = strings.TrimSpace(num1)
	num1Int, err := strconv.ParseFloat(num1, 64)
	if err != nil {
		fmt.Println("A sua escolha deve ser um número inteiro")
		return
	}

	if calc == "Raiz" {
		raiz := operacoes.Raiz{Num1: num1Int}
		calcular(raiz, calc)
		return
	}

	fmt.Println("Escolha o num2")
	scanner.Scan()
	num2 := scanner.Text()
	num2 = strings.TrimSpace(num2)
	num2Int, err := strconv.ParseFloat(num2, 64)
	if err != nil {
		fmt.Println("A sua escolha deve ser um número inteiro")
		return
	}

	switch calc {
	case "Soma":
		soma := operacoes.Soma{Num1: num1Int, Num2: num2Int}
		calcular(soma, calc)
	case "Subtracao":
		sub := operacoes.Subtracao{Num1: num1Int, Num2: num2Int}
		calcular(sub, calc)
	case "Div":
		div := operacoes.Div{Num1: num1Int, Num2: num2Int}
		calcular(div, calc)
	case "Multi":
		multi := operacoes.Multi{Num1: num1Int, Num2: num2Int}
		calcular(multi, calc)
	}
}

func ChooseFunc(nome string) {
	switch nome {
	case "+":
		calc("Soma")
	case "-":
		calc("Subtracao")
	case "/":
		calc("Div")
	case "*":
		calc("Multi")
	case "Raiz":
		calc("Raiz")
	default:
		fmt.Println("Operação inválida")
		return
	}
}
