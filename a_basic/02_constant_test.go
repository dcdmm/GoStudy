// 常量与iota

package a_basic

import (
	"fmt"
	"testing"
)

func TestConstant(t *testing.T) {
	// const声明常量,值必须在编译期确定;可以声明在包级或函数内
	const pi = 3.14159
	const maxRetry = 3
	fmt.Println(pi, maxRetry) // print->3.14159 3

	// Go的不同数值类型之间不会隐式转换(int不能直接赋给float64)
	// 无类型常量(untyped constant): 声明时不写类型,没有固定类型,使用时按上下文确定,因此可以赋给int也可以赋给float64
	const ten = 10
	var a int = ten
	var b float64 = ten
	fmt.Printf("%T %T\n", a, b) // print->int float64

	// 声明时写了类型的常量,类型就固定了
	const typedTen int = 10
	// var c float64 = typedTen // 编译错误: cannot use typedTen (constant 10 of type int) as float64 value in variable declaration

	// iota: const块内的行号计数器,从0开始每行加1,每个const块重新从0开始
	// 省略右侧时沿用上一行的表达式
	const (
		statusPending = iota
		statusRunning
		statusDone
	)
	fmt.Println(statusPending, statusRunning, statusDone) // print->0 1 2

	// iota可以参与表达式;_是空白标识符,用于丢弃不需要的值(这里丢掉iota为0的那一行)
	const (
		_  = iota
		kb = 1 << (10 * iota)
		mb
		gb
	)
	fmt.Println(kb, mb, gb) // print->1024 1048576 1073741824
}
