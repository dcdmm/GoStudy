// 指针

package b_types

import (
	"fmt"
	"testing"
)

// 参数按值传递: 函数拿到的是实参的副本,修改副本不影响调用方
func incByValue(n int) {
	n++
	fmt.Println("in func:", n) // print->in func: 3
}

// 参数传指针: 函数拿到的是实参的地址,通过地址修改会影响调用方
func incByPointer(p *int) {
	*p++
}

// 返回局部变量的地址是安全的: 编译器发现c逃逸到函数外,会自动把它分配到堆上,由GC管理
func newCounter() *int {
	c := 100
	return &c
}

func TestPointer(t *testing.T) {
	// &x: 取x的地址;*int: 指向int的指针类型;*p: 读写p指向的值
	x := 1
	p := &x
	fmt.Printf("%T %v\n", p, *p) // print->*int 1
	*p = 2
	fmt.Println(x) // print->2
	fmt.Println("***********************************")

	incByValue(x)
	fmt.Println(x) // print->2
	incByPointer(&x)
	fmt.Println(x) // print->3
	fmt.Println("***********************************")

	fmt.Println(*newCounter()) // print->100
	fmt.Println("***********************************")

	// 指针的零值是nil,对nil指针解引用会触发panic
	var np *int
	fmt.Println(np == nil) // print->true
	// fmt.Println(*np) // panic: runtime error: invalid memory address or nil pointer dereference
}
