// 常量与iota

package a_basic

import (
	"fmt"
	"testing"
)

func TestConstant(t *testing.T) {
	// const声明常量,值必须在编译期确定
	const pi = 3.14159
	const maxRetry = 3
	fmt.Println(pi, maxRetry) // print->3.14159 3

	// 数值类型之间不会隐式转换,但无类型常量(untyped constant,即不写类型的常量)使用时按上下文确定类型
	const ten = 10
	var a int = ten
	var b float64 = ten
	fmt.Printf("%T %T\n", a, b) // print->int float64

	// 写了类型的常量(类型固定)
	const typedTen int = 10
	// var c float64 = typedTen // 报错: cannot use typedTen (constant 10 of type int) as float64 value in variable declaration

	// iota: const块内的行号(从0开始逐行加1),常用于定义枚举;省略右侧时沿用上一行的表达式
	const (
		statusPending = iota
		statusRunning
		statusDone
	) // 同时声明多个常量
	fmt.Println(statusPending, statusRunning, statusDone) // print->0 1 2

	// iota可参与表达式;_(空白标识符)丢弃iota为0的值
	const (
		_  = iota             // iota=0
		kb = 1 << (10 * iota) // iota=1, 1<<10
		mb                    // iota=2, 1<<20
		gb                    // iota=3, 1<<30
	)
	fmt.Println(kb, mb, gb) // print->1024 1048576 1073741824
}
