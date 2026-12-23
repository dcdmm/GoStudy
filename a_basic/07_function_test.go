// 函数、多返回值与可变参数
// Go不支持默认参数和函数重载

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

// 命名返回值: 给返回值起名,相当于在函数开头声明了这些变量(初始为零值)
// 只写return时,按声明顺序返回这些变量的当前值;也可以显式写出返回值,两种return可以混用
// 类型相同时可合并写,如(w, h int);返回值要么全部命名,要么全部不命名
// func bad() (name string, int) // 报错: syntax error: missing parameter type
func parseUser(s string) (name string, age int, ok bool) {
	if s == "" {
		return // 未赋值,返回零值: "" 0 false
	}
	name = s
	age = 18
	ok = true
	return // 等价于return name, age, ok
}

// 可变参数: ...T只能放在最后,函数内nums的类型是[]int
func sum(nums ...int) int {
	total := 0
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

	name, age, ok := parseUser("Tom")
	fmt.Println(name, age, ok) // print->Tom 18 true
	name, age, ok = parseUser("")
	fmt.Printf("%q %v %v\n", name, age, ok) // print->"" 0 false
	name, age, ok = parseUser("admin")
	fmt.Println(name, age, ok) // print->admin 18 true

	fmt.Println(sum(), sum(1, 2, 3)) // print->0 6
}
