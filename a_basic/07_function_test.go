// 函数、多返回值与可变参数

package a_basic

import (
	"fmt"
	"testing"
)

// func name(params) returnType {}: 相邻参数类型相同时可只写最后一个
func add(a, b int) int {
	return a + b
}

// 多返回值: 返回类型用()括起来
func divMod(a, b int) (int, int) {
	return a / b, a % b
}

// 命名返回值: 相当于在函数开头声明的变量(初始为零值),return可不写返回值
func rectSize(w, h int) (area, perimeter int) {
	area = w * h
	perimeter = 2 * (w + h)
	return
}

// 可变参数: ...T只能放在最后,函数内nums的类型是[]int
func sum(nums ...int) int {
	total := 0
	// for _, n := range nums: 依次取出每个元素,_忽略索引
	for _, n := range nums {
		total += n
	}
	return total
}

func TestFunction(t *testing.T) {
	fmt.Println(add(1, 2)) // print->3

	q, r := divMod(7, 2)
	fmt.Println(q, r) // print->3 1

	// 不需要的返回值用_忽略
	_, r2 := divMod(9, 4)
	fmt.Println(r2) // print->1

	area, perimeter := rectSize(3, 4)
	fmt.Println(area, perimeter) // print->12 14

	fmt.Println(sum(), sum(1, 2, 3)) // print->0 6

	// Go不支持默认参数和函数重载
}
