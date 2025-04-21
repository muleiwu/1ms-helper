package Question

import (
	"fmt"
	"github.com/gookit/color"
	"strings"
)

type ConfirmationQuestion struct {
}

func (q ConfirmationQuestion) Execute(question string, def any) any {
	color.Print(question)
	input, _ := q.readInput()
	return q.validateInput(input, def.(bool))
}

func (q ConfirmationQuestion) readInput() (string, error) {
	var input string
	_, err := fmt.Scanln(&input)
	return input, err
}

func (q ConfirmationQuestion) validateInput(input string, def bool) any {
	if input == "" {
		return def
	}
	switch strings.ToLower(input) {
	case "y":
		return true
	case "n":
		return false
	default:
		return q.Execute("\n<warn>无效输入，请重新输入 (y/n): </>", def)
	}
}
