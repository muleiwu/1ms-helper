package main

import (
	"fmt"

	"github.com/muleiwu/axon"
)

func main() {
	question := axon.Confirm("<warn>您确认已经在毫秒镜像注册账号? (y/n) 默认:n</>", false)

	fmt.Println(question)
}
