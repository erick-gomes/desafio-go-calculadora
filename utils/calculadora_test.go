package calculadora

import (
	"testing"
)

func TestSomar(t *testing.T) {
	x, y := 10, 5
	esperado := 15

	resultado := Somar(x, y)

	if resultado != esperado {
		t.Errorf("Somar(%d, %d) = %d; esperado %d", x, y, resultado, esperado)
	}
}

func TestSubtrair(t *testing.T) {
	x, y := 10, 5
	esperado := 5

	resultado := Subtrair(x, y)

	if resultado != esperado {
		t.Errorf("Subtrair(%d, %d) = %d; esperado %d", x, y, resultado, esperado)
	}
}

func TestMultiplicar(t *testing.T) {
	x, y := 10, 5
	esperado := 50

	resultado := Multiplicar(x, y)

	if resultado != esperado {
		t.Errorf("Multiplicar(%d, %d) = %d; esperado %d", x, y, resultado, esperado)
	}
}

func TestDividir(t *testing.T) {
	x, y := 10, 5
	esperado := 2

	resultado := Dividir(x, y)

	if resultado != esperado {
		t.Errorf("Dividir(%d, %d) = %d; esperado %d", x, y, resultado, esperado)
	}
}
