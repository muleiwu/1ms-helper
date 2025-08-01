/*
Package Lib 提供应用程序的公共库函数

Ask 提供用户交互功能的统一接口，封装了各种类型的用户输入问题，
包括确认问题、密码输入、电话号码验证等。
*/

package Lib

import "mliev.com/1ms-helper/app/Lib/Question"

// Ask 用户交互类
// 提供各种用户输入场景的统一接口
type Ask struct{}

// ConfirmationQuestion 询问用户确认问题
// question: 要显示给用户的问题文本
// def: 默认值，当用户直接按回车时使用
// 返回: 用户的选择结果(true/false)
func (a Ask) ConfirmationQuestion(question string, def bool) bool {
	return Question.ConfirmationQuestion{}.Execute(question, def).(bool)
}

// Question 询问用户普通问题
// question: 要显示给用户的问题文本
// def: 默认值，当用户直接按回车时使用
// 返回: 用户输入的字符串
func (a Ask) Question(question string, def string) string {
	return Question.Question{}.Execute(question, def).(string)
}

// PhoneNumber 询问用户电话号码
// 包含格式验证功能
// question: 要显示给用户的问题文本
// def: 默认值，当用户直接按回车时使用
// 返回: 经过验证的电话号码字符串
func (a Ask) PhoneNumber(question string, def string) string {
	return Question.PhoneNumber{}.Execute(question, def).(string)
}

// Password 询问用户密码
// 输入过程中密码会被隐藏显示
// question: 要显示给用户的问题文本
// def: 默认值，当用户直接按回车时使用
// 返回: 用户输入的密码字符串
func (a Ask) Password(question string, def string) string {
	return Question.Password{}.Execute(question, def).(string)
}

// Selection 让用户从列表中选择一项
// question: 要显示给用户的问题文本
// items: 选择项列表
// 返回: 用户选择的项目的Value，如果选择退出则返回"exit"
func (a Ask) Selection(question string, items []Question.SelectionItem) string {
	return Question.SelectionQuestion{}.Execute(question, items)
}
