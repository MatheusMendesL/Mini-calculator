package operacoes

import (
	"_024_errors_exercicio/errorMsg"
	"math"
)

type Operacao interface {
	Resultado() (float64, error)
}

// mudar para uma struct ou 2 para ter a raiz
// tentar mudar para outros pacotes

type Soma struct {
	Num1 float64
	Num2 float64
}

type Subtracao struct {
	Num1 float64
	Num2 float64
}

type Div struct {
	Num1 float64
	Num2 float64
}

type Multi struct {
	Num1 float64
	Num2 float64
}

type Raiz struct {
	Num1 float64
}

func (s Soma) Resultado() (float64, error) {
	sum := s.Num1 + s.Num2
	return sum, nil
}

func (s Subtracao) Resultado() (float64, error) {
	sub := s.Num1 - s.Num2
	return sub, nil
}

func (d Div) Resultado() (float64, error) {
	if d.Num2 == 0 {
		err := errorMsg.CalcError{Msg: "O segundo número não pode ser zero"}
		return 0, err
	}
	div := d.Num1 / d.Num2
	return div, nil
}

func (m Multi) Resultado() (float64, error) {
	multi := m.Num1 * m.Num2
	return multi, nil
}

func (r Raiz) Resultado() (float64, error) {
	if r.Num1 < 0 {
		err := errorMsg.CalcError{Msg: "O número não pode ser negativo"}
		return 0, err
	}

	raiz := math.Sqrt(r.Num1)
	return raiz, nil
}
