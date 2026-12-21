// 变量与零值

package a_basic

import (
	"fmt"
	"testing"
)

// 包级变量只能用var声明
var appVersion = "1.0"

// badVersion := "1.0" // 报错: syntax error: non-declaration statement outside function body

var (
	serverHost = "localhost"
	serverPort = 8080
) // 同时声明多个变量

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

	// var name type = value: 显式指定类型并赋值
	var count int64 = 100
	var ratio float64 = 1
	fmt.Printf("%v %T, %v %T\n", count, count, ratio, ratio) // print->100 int64, 1 float64

	// var name = value: 省略类型,由值自动推断
	var count2 = 100
	var ratio2 = 1
	fmt.Printf("%v %T, %v %T\n", count2, count2, ratio2, ratio2) // print->100 int, 1 int

	// :=声明并初始化新变量,类型自动推断,只能在函数内使用;给已有变量赋值用=
	n := 10
	name, age := "Tom", 18
	fmt.Printf("%T %T %T\n", n, name, age) // print->int string int

	// 多变量:=中至少有一个新变量即可,已有的n只被赋值
	n, w := 20, "new"
	fmt.Println(n, w) // print->20 new
	// n, w := 30, "x" // 报错: no new variables on left side of :=

	fmt.Println(appVersion, serverHost, serverPort) // print->1.0 localhost 8080

	// 局部变量声明后未使用会报错
	// var unused int // 报错: declared and not used: unused
}
