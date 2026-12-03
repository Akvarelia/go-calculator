# API-документация калькулятора

Документ автоматически формируется из комментариев Go с помощью команды go doc example.com/go-calculator/calculator.

Обновляется при каждом запуске workflow GitHub Actions. В CI создаётся артефакт api-documentation.

```text
package calculator // import "example.com/go-calculator/calculator"

Package calculator содержит математические функции простого калькулятора.

func Add(a, b float64) float64
```
