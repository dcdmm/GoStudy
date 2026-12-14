// 变量与零值
// 运行: go test -v -run '^TestVariable$' ./a_basic

package a_basic

import (
	"fmt"
	"testing"
)

// 包级变量只能用var声明
var appVersion = "1.0"

var (
	serverHost = "localhost"
	serverPort = 8080
)

func TestVariable(t *testing.T) {
	// 零值(zero value): 声明时未赋值的变量自动取零值,数值为0,bool为false,string为""
	var i int
	var f float64
	var b bool
	var s string

	// Printf的格式化动词:
	// %v: 按值的默认格式输出
	// %q: 给字符串加上双引号输出,便于看清空字符串
	// %T: 输出值的类型
	fmt.Printf("%v %v %v %q\n", i, f, b, s) // print->0 0 false ""
	fmt.Printf("%T %T %T %T\n", i, f, b, s) // print->int float64 bool string

	// :=声明并初始化新变量,类型自动推断,只能在函数内使用;给已有变量赋值用=
	n := 10
	name, age := "Tom", 18
	fmt.Printf("%T %T %T\n", n, name, age) // print->int string int

	// 多变量:=中至少有一个新变量即可,已有的n只被赋值
	n, w := 20, "new"
	fmt.Println(n, w) // print->20 new
	// n, w := 30, "x" // 编译错误: no new variables on left side of :=

	fmt.Println(appVersion, serverHost, serverPort) // print->1.0 localhost 8080

	// 局部变量声明后未使用会编译错误
	// var unused int // declared and not used: unused
}
