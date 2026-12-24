// 接口

package c_methods_interfaces

import (
	"fmt"
	"math"
	"testing"
)

// 接口(interface): 规定类型必须满足的要求,写作type name interface { methods }
// 如shape要求类型拥有方法area() float64
type shape interface {
	area() float64
}

type circle struct {
	radius float64
}

func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

// 参数类型是接口: 可以传入任何实现了shape的类型
func totalArea(shapes []shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.area()
	}
	return total
}

type resizer interface {
	scale(factor float64)
}

func TestInterface(t *testing.T) {
	// 接口的实现是自动的: 类型拥有接口要求的全部方法(方法名、参数、返回值都一致),就实现了该接口,不需要写任何声明
	// 接口shape只要求area() float64,rect和circle都有这个方法,所以都实现了shape
	var s shape = rect{width: 2, height: 3}
	// s中存的是哪个类型的值,s.area()就执行哪个类型的area()
	fmt.Printf("%T %v\n", s, s.area()) // print->c_methods_interfaces.rect 6
	s = circle{radius: 1}
	fmt.Printf("%T %v\n", s, s.area()) // print->c_methods_interfaces.circle 3.141592653589793
	shapes := []shape{rect{width: 2, height: 3}, circle{radius: 1}}
	fmt.Println(totalArea(shapes)) // print->9.141592653589793
	fmt.Println("***********************************")

	// 类型是否实现接口,还取决于方法的接收者:
	// 1. 值接收者的方法,rect和*rect都拥有(通过指针总能取到值)
	// area定义为func (r rect) area(),所以rect和*rect都实现了shape
	s = &rect{width: 2, height: 3}
	fmt.Printf("%T %v\n", s, s.area()) // print->*c_methods_interfaces.rect 6
	// 2. 指针接收者的方法,只有*rect拥有(接口中存的值是副本,通过它修改不到原数据,所以不允许)
	// scale定义为func (r *rect) scale(...),所以只有*rect实现了resizer,赋值时必须用&
	var rs resizer = &rect{width: 1, height: 1}
	rs.scale(2)
	fmt.Println(rs) // print->&{2 2}
	// var bad resizer = rect{width: 1, height: 1} // 报错: cannot use rect{…} (value of struct type rect) as resizer value in variable declaration: rect does not implement resizer (method scale has pointer receiver)
}
