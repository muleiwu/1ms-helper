package Lib

import "mliev.com/1ms-helper/app/Lib/Question"

type Ask struct{}

func (a Ask) ConfirmationQuestion(question string, def bool) bool {
	return Question.ConfirmationQuestion{}.Execute(question, def).(bool)
}

func (a Ask) Question(question string, def string) string {
	return Question.Question{}.Execute(question, def).(string)
}

func (a Ask) PhoneNumber(question string, def string) string {
	return Question.PhoneNumber{}.Execute(question, def).(string)
}

func (a Ask) Password(question string, def string) string {
	return Question.Password{}.Execute(question, def).(string)
}
