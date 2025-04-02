package main

import (
	"fmt"
	"mliev.com/1ms-helper/app/Lib"
)

func main() {
	question := Lib.Ask{}.ConfirmationQuestion("<warn>您确认已经在毫秒镜像注册账号? (y/n) 默认:n</>", false)

	fmt.Println(question)
}
