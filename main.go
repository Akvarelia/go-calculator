package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"example.com/go-calculator/calculator"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	first, err := readNumber(reader, "Введите первое число: ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}

	second, err := readNumber(reader, "Введите второе число: ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}

	fmt.Printf("Результат сложения: %g\n", calculator.Add(first, second))
}

func readNumber(reader *bufio.Reader, prompt string) (float64, error) {
	fmt.Print(prompt)

	input, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return 0, fmt.Errorf("не удалось прочитать число: %w", err)
	}

	// Разрешаем ввод десятичных чисел как через точку, так и через запятую.
	normalized := strings.ReplaceAll(strings.TrimSpace(input), ",", ".")
	value, parseErr := strconv.ParseFloat(normalized, 64)
	if parseErr != nil {
		return 0, fmt.Errorf("%q не является корректным числом", strings.TrimSpace(input))
	}

	return value, nil
}
