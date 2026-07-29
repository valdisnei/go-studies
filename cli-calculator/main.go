package main

import (
	"flag"
	"fmt"
	"os"
)

func OperationFor(symbol string) (Operation, error) {
	switch symbol {
	case "+":
		return Add{}, nil
	case "-":
		return Subtract{}, nil
	case "*":
		return Multiply{}, nil
	case "/":
		return Divide{}, nil
	default:
		return nil, fmt.Errorf("unknow operator %q", symbol)
	}
}

type Operation interface {
	Execute(a, b float64) (float64, error)
}

type Divide struct{}

func (Divide) Execute(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

type Multiply struct{}

func (Multiply) Execute(a, b float64) (float64, error) {
	return a * b, nil
}

type Add struct{}

func (Add) Execute(a, b float64) (float64, error) {
	return a + b, nil
}

type Subtract struct{}

func (Subtract) Execute(a, b float64) (float64, error) {
	return a - b, nil
}

func main() {
	a := flag.Float64("a", 0, "first operand")
	b := flag.Float64("b", 0, "second operand")
	op := flag.String("op", "+", "operation: +,-,*,/")
	flag.Parse()

	operation, err := OperationFor(*op)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error", err)
		os.Exit(1)
	}

	result, err := operation.Execute(*a, *b)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("Result:", result)
}
