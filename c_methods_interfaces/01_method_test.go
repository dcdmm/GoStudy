// 方法与接收者

package c_methods_interfaces

import (
	"fmt"
	"testing"
)

type rect struct {
	width, height float64
}

// 方法: 属于某个类型的函数,写作func (r T) name(params) results
// (r T)叫接收者(receiver),相当于一个写在函数名前面的特殊参数: 调用x.area()时,点号前的x会传给r
// 接收者名一般取类型名的首字母小写,如rect用r,不用this、self
// 值接收者(r rect): 和普通参数一样按值传递,r是x的副本,适合只读取不修改的方法
func (r rect) area() float64 {
	return r.width * r.height
}

// 值接收者中给字段赋值: 改的是副本r自己的字段,调用者不受影响
// 但如果字段是slice、map、指针,通过它修改指向的数据仍会影响调用者(浅复制)
func (r rect) scaleByValue(factor float64) {
	r.width *= factor
	r.height *= factor
}

// 指针接收者: r指向调用者本身,修改会生效,同时避免复制整个struct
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
