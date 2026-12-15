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

// 传指针: 通过指针修改调用方的变量
func incByPointer(p *int) {
	*p++
}

// 返回局部变量的地址是安全的,该变量会一直有效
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

	

	incByValue(x)
	fmt.Println(x) // print->2
	incByPointer(&x)
	fmt.Println(x) // print->3

	fmt.Println(*newCounter()) // print->100

	// new(T): 创建一个T类型的零值,返回指向它的指针
	q := new(int)
	fmt.Println(*q) // print->0

	// 指针的零值是nil,对nil指针解引用会触发panic(运行时错误,程序崩溃)
	var np *int
	fmt.Println(np == nil) // print->true
	// fmt.Println(*np) // panic: runtime error: invalid memory address or nil pointer dereference

	// 不支持指针运算
	// p++ // 报错: invalid operation: p++ (non-numeric type *int)
}
