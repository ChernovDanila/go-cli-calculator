package main

import (
	"errors"
	"fmt"
)

var ErrOutOfRange = errors.New("value must be between -1000 and 1000")
var ErrDivisionByZero = errors.New("division by zero")
var ErrWrongOperation = errors.New("invalid operation")

type OutOfRangeError struct {
	Value int
}

func (e *OutOfRangeError) Error() string {
	return fmt.Sprintf("value %d is out of allowed range", e.Value)
}

func Calculate(a, b int, operation string) (int, string, error) {

	exp := fmt.Sprintf("%d %s %d = ", a, operation, b)

	if a < -1000 || a > 1000 {
		return 0, exp, &OutOfRangeError{Value: a}
	}

	if b < -1000 || b > 1000 {
		return 0, exp, &OutOfRangeError{Value: b}
	}

	switch operation {
	case "+":
		return a + b, exp, nil
	case "-":
		return a - b, exp, nil
	case "*":
		return a * b, exp, nil
	case "/":
		if b == 0 {
			return 0, exp, ErrDivisionByZero
		}
		return a / b, exp, nil
	default:
		return 0, exp, fmt.Errorf("unsupported operation %q: %w", operation, ErrWrongOperation)
	}

}

func PrintError(exp string, err string) {
	fmt.Println("")
	fmt.Println("___________________________________")
	fmt.Printf("----->Произошла ошибка: %s \nПри вычислении введенного примера - %s \n", err, exp)
	fmt.Println("___________________________________")
	fmt.Println("")
}

func main() {

	var a, b int
	var operation string

	for {
		fmt.Printf("Добро пожаловать в простой калькулятор. Я умею выполнять операции:\n- Сложения (+)\n- Вычитания (-)\n- Умножения (*)\n- Деления (/)\np.s. Я простой калькулятор и работаю только с целочисленными значениями!\n")
		fmt.Println("Введите число:")
		fmt.Scan(&a)
		fmt.Println("Введите операцию:")
		fmt.Scan(&operation)
		fmt.Println("Введите число:")
		fmt.Scan(&b)

		result, exp, err := Calculate(a, b, operation)

		if err != nil {
			var rangeErr *OutOfRangeError

			switch {
			case errors.As(err, &rangeErr):
				fmt.Printf("Число %d вне допустимого диапазона\n", rangeErr.Value)
			case errors.Is(err, ErrDivisionByZero):
				fmt.Println("Деление на ноль")
			case errors.Is(err, ErrOutOfRange):
				fmt.Println("Число вне диапазона")
			}
			PrintError(exp, err.Error())

		} else {
			fmt.Println("")
			fmt.Println("___________________________________")
			fmt.Printf("----->Результат: %s = %d\n", exp, result)
			fmt.Println("___________________________________")
			fmt.Println("")
		}

	}

}
