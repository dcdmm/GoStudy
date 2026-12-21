// 接口

package c_methods_interfaces

import (
	"fmt"
	"math"
	"testing"
)

// 接口(interface): 一组方法签名,写作type name interface { methods }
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

type point struct {
	x, y int
}

// fmt.Stringer是标准库的接口,只有一个方法String() string
// 实现了它的类型,用fmt输出时会调用String()得到要显示的内容
func (p point) String() string {
	// fmt.Sprintf: 按格式生成字符串并返回,不输出
	return fmt.Sprintf("(%d, %d)", p.x, p.y)
}

func TestInterface(t *testing.T) {
	// 实现接口不需要声明: 类型只要拥有接口要求的全部方法,就自动实现了该接口
	// rect(01_method中定义)和circle都有area() float64方法,所以都实现了shape
	var s shape = rect{width: 2, height: 3}
	fmt.Println(s.area()) // print->6
	// 接口变量内部保存了具体类型和具体值,调用方法时执行的是具体类型的方法
	s = circle{radius: 1}
	fmt.Println(s.area()) // print->3.141592653589793
	fmt.Printf("%T\n", s) // print->c_methods_interfaces.circle
	shapes := []shape{rect{width: 2, height: 3}, circle{radius: 1}}
	fmt.Println(totalArea(shapes)) // print->9.141592653589793
	fmt.Println("***********************************")

	// rect的scale是指针接收者,这个方法只属于*rect,所以只有*rect实现了resizer,rect没有
	// (01_method中变量r能调用r.scale(),是因为Go自动取了地址;赋值给接口时不会自动取地址)
	var rs resizer = &rect{width: 1, height: 1}
	rs.scale(2)
	fmt.Println(rs) // print->&{2 2}
	// var bad resizer = rect{width: 1, height: 1} // 报错: cannot use rect{…} (value of struct type rect) as resizer value in variable declaration: rect does not implement resizer (method scale has pointer receiver)
	fmt.Println("***********************************")

	// 标准库的接口一般很小,常以er结尾,如fmt.Stringer、io.Reader
	p := point{x: 1, y: 2}
	fmt.Println(p)           // print->(1, 2)
	fmt.Printf("点: %v\n", p) // print->点: (1, 2)
}
