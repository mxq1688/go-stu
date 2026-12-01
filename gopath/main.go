package main // 声明 main 包，表明当前是一个可执行程序

import (
	"fmt"

	"github.com/google/uuid"
)

func main() { // main函数，是程序执行的入口
	fmt.Println("Hello 这是你第一个GO程序，开始进入GO世界吧") // 在终端打印
	fmt.Println("uuid:", uuid.NewString())    // 使用手动放进 src 的第三方包
}
