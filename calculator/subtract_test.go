package calculator

import "testing"

func TestSubtract(t *testing.T) {
	tests := []struct {
		name string
		a, b float64
		want float64
	}{
		{
			name: "положительные числа",
			a:    9,
			b:    4,
			want: 5,
		},
		{
			name: "отрицательный результат",
			a:    3,
			b:    8,
			want: -5,
		},
		{
			name: "отрицательные числа",
			a:    -5,
			b:    -2,
			want: -3,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Subtract(test.a, test.b); got != test.want {
				t.Errorf(
					"Subtract(%v, %v) = %v; ожидается %v",
					test.a,
					test.b,
					got,
					test.want,
				)
			}
		})
	}
}
