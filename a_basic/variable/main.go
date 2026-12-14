// 变量与零值

// 可执行程序必须是package main,且包含main函数
package main

import "fmt"

// 包级变量只能用var声明,不能用:=
var version = "1.0"

// 多个变量可以用var()分组声明
var (
	host = "localhost"
	port = 8080
)

func main() {
	// 1. var 变量名 类型: 未显式初始化的变量会被赋予该类型的零值
	var i int
	var f float64
	var b bool
	var s string
	// %v: 按默认格式输出;%q: 输出带引号的字符串
	fmt.Printf("%v %v %v %q\n", i, f, b, s) // print->0 0 false ""

	// 2. var 变量名 = 值: 省略类型,由值推断
	var n = 10
	// %T: 输出值的类型
	fmt.Printf("%v %T\n", n, n) // print->10 int

	// 3. 一次声明多个变量,省略类型时各变量的类型可以不同
	var x, y int = 1, 2
	var name, age = "Tom", 18
	fmt.Println(x, y, name, age) // print->1 2 Tom 18

	// 4. 短变量声明(:=): 只能在函数内使用
	z := 3.14
	fmt.Printf("%v %T\n", z, z) // print->3.14 float64

	// :=左侧至少要有一个新变量,已存在的变量只是被重新赋值
	z, w := 2.71, "new"
	fmt.Println(z, w) // print->2.71 new
	// z := 1.0 // 编译错误: no new variables on left side of :=

	// 5. 赋值(=): 变量的类型在声明时确定,之后不能赋其他类型的值
	n = 20
	// n = "hello" // 编译错误: cannot use "hello" (untyped string constant) as int value in assignment
	fmt.Println(n) // print->20

	// 多重赋值: 右侧全部求值后再赋给左侧,可直接交换变量
	x, y = y, x
	fmt.Println(x, y) // print->2 1

	fmt.Println(version, host, port) // print->1.0 localhost 8080

	// 局部变量声明后未使用会导致编译错误,包级变量不受此限制
	// var unused int // 编译错误: declared and not used: unused
}
