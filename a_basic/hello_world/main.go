// Hello, World

// 可执行程序必须是package main,且包含main函数
package main

import "fmt"

// main是程序入口,没有参数和返回值
func main() {
	fmt.Println("aaHello, 世界") // print->Hello, 世界

	// :=声明并初始化,类型自动推断;只能在函数内使用,包级变量需用var
	// 声明了但未使用的变量或import会导致编译错误
	name := "Gopher"

	// 格式化动词: %s字符串,%d整数,%v任意值
	fmt.Printf("你好, %s! 今年是%d年\n", name, 2026) // print->你好, Gopher! 今年是2026年
}
