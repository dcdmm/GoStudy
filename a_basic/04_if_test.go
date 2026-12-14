// if条件判断

package a_basic

import (
	"fmt"
	"testing"
)

func TestIf(t *testing.T) {
	x := 7
	if x > 10 {
		fmt.Println("big")
	} else if x > 5 {
		fmt.Println("medium") // print->medium
	} else {
		fmt.Println("small")
	}

	// if init; condition {}: init中声明的变量只在if/else内有效
	if n := x * 2; n > 10 {
		fmt.Println(n) // print->14
	}
	// fmt.Println(n) // 报错: undefined: n

	// 没有三元运算符(cond ? a : b),用if/else代替
	result := "odd"
	if x%2 == 0 {
		result = "even"
	}
	fmt.Println(result) // print->odd
}
