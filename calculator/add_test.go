package calculator

import (
	"math"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		a    float64
		b    float64
		want float64
	}{
		{name: "положительные числа", a: 2, b: 3, want: 5},
		{name: "отрицательные числа", a: -4, b: -6, want: -10},
		{name: "разные знаки", a: 10, b: -3, want: 7},
		{name: "ноль", a: 0, b: 8, want: 8},
		{name: "десятичные числа", a: 1.25, b: 2.5, want: 3.75},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Add(test.a, test.b)
			if math.Abs(got-test.want) > 1e-9 {
				t.Errorf("Add(%v, %v) = %v; ожидается %v", test.a, test.b, got, test.want)
			}
		})
	}
}
