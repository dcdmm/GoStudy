// 函数值与闭包

package b_types

import (
	"fmt"
	"testing"
)

func plus(a, b int) int {
	return a + b
}

// 函数作为参数: 参数f的类型是func(int, int) int
func apply(a, b int, f func(int, int) int) int {
	return f(a, b)
}

// 函数作为返回值(无状态): 返回的函数没有使用外部变量,同样的参数每次调用结果都相同
func getOp(isAdd bool) func(int, int) int {
	if isAdd {
		return plus
	}
	return func(a, b int) int { return a - b }
}

// 函数作为返回值(闭包,有状态): 返回的匿名函数使用了外部变量count
// count被返回的函数引用,所以makeCounter返回后count仍然存在
// 每次调用返回的函数(如c1()),都是对这同一个count加1
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func TestClosure(t *testing.T) {
	f := plus
	fmt.Printf("%T\n", f)          // print->func(int, int) int
	fmt.Println(f(1, 2))           // print->3
	fmt.Println(apply(3, 4, plus)) // print->7
	add, sub := getOp(true), getOp(false)
	fmt.Println(add(3, 4), sub(5, 2)) // print->7 3
	fmt.Println("***********************************")

	// 匿名函数: 没有名字的函数,可以赋值给变量,也可以直接作为参数
	double := func(x int) int { return x * 2 }
	fmt.Println(double(5))                                        // print->10
	fmt.Println(apply(3, 4, func(a, b int) int { return a * b })) // print->12
	fmt.Println("***********************************")

	// 定义后直接加()立即调用,常用于defer func() {...}()
	func() {
		fmt.Println("立即调用") // print->立即调用
	}()
	fmt.Println("***********************************")

	// 闭包(closure): 匿名函数使用外部变量时,用的是变量本身而不是副本,在函数内修改会影响外部
	x := 1
	incX := func() { x++ }
	incX()
	incX()
	fmt.Println(x) // print->3
	// c1带有自己的count,所以同样调用c1(),每次结果都不同
	// 每次调用makeCounter都会创建一个新的count,所以c1和c2各自计数,互不影响
	c1 := makeCounter()
	fmt.Println(c1(), c1(), c1()) // print->1 2 3
	c2 := makeCounter()
	fmt.Println(c2(), c1()) // print->1 4
}
