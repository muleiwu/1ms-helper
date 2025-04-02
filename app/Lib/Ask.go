package Lib

import "mliev.com/1ms-helper/app/Lib/Question"

type Ask struct{}

func (a Ask) ConfirmationQuestion(question string, def bool) bool {
	return Question.ConfirmationQuestion{}.Execute(question, def)
}

func (a Ask) Question(question string, def string) string {
	return Question.Question{}.Execute(question, def)
}
