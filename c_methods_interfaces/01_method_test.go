// 方法与接收者

package c_methods_interfaces

import (
	"fmt"
	"testing"
)

type rect struct {
	width, height float64
}

// 方法: 带接收者(receiver)的函数,写作func (r T) name(params) results,调用时写value.name(args)
// 接收者名一般取类型名的首字母小写,如r,不用this、self
// 值接收者: r是调用者的副本,适合只读取不修改的方法
func (r rect) area() float64 {
	return r.width * r.height
}

// 值接收者中修改字段: 只修改了副本,调用者不受影响
func (r rect) scaleByValue(factor float64) {
	r.width *= factor
	r.height *= factor
}

// 指针接收者: r指向调用者本身,修改会生效,同时避免复制整个struct
// 需要修改接收者或struct较大时用指针接收者;同一类型的方法一般统一用一种接收者(这里为了对比混用了两种)
func (r *rect) scale(factor float64) {
	r.width *= factor
	r.height *= factor
}

// 不只是struct,当前包中定义的任何类型都可以定义方法
type celsius float64

func (c celsius) fahrenheit() float64 {
	return float64(c)*9/5 + 32
}

// 只能给当前包中定义的类型定义方法
// func (n int) double() int { return n * 2 } // 报错: cannot define new methods on non-local type int

func TestMethod(t *testing.T) {
	r := rect{width: 2, height: 3}
	fmt.Println(r.area()) // print->6
	fmt.Println("***********************************")

	r.scaleByValue(2)
	fmt.Println(r) // print->{2 3}
	// r是变量时,Go会自动取地址: r.scale(2)等价于(&r).scale(2)
	r.scale(2)
	fmt.Println(r) // print->{4 6}
	// 指针调用值接收者方法时,Go会自动解引用: p.area()等价于(*p).area()
	p := &rect{width: 1, height: 5}
	fmt.Println(p.area()) // print->5
	fmt.Println("***********************************")

	c := celsius(100)
	fmt.Println(c.fahrenheit()) // print->212
}
