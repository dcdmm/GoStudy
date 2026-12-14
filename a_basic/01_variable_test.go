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
	// 未初始化的变量为零值
	var i int
	var f float64
	var b bool
	var s string
	// %v默认格式,%q带引号的字符串,%T类型
	fmt.Printf("%v %v %v %q\n", i, f, b, s) // print->0 0 false ""

	// :=声明并推断类型,只能在函数内使用
	n := 10
	name, age := "Tom", 18
	fmt.Printf("%T %T %T\n", n, name, age) // print->int string int

	// :=左侧至少要有一个新变量,已有变量只做赋值
	n, w := 20, "new"
	fmt.Println(n, w) // print->20 new

	fmt.Println(appVersion, serverHost, serverPort) // print->1.0 localhost 8080

	// 局部变量声明后未使用会编译错误
	// var unused int // declared and not used: unused
}
