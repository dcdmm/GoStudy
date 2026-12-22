// any与类型断言

package c_methods_interfaces

import (
	"fmt"
	"testing"
)

func TestTypeAssertion(t *testing.T) {
	// any是interface{}的别名: 没有要求任何方法,所以任何类型的值都可以存入
	var a any = 10
	fmt.Printf("%T %v\n", a, a) // print->int 10
	a = "hello"
	fmt.Printf("%T %v\n", a, a) // print->string hello
	// 元素类型不同时,可以用[]any、map[string]any
	info := map[string]any{"name": "Tom", "age": 18}
	fmt.Println(info) // print->map[age:18 name:Tom]
	// a的类型是any,即使存入的是string,也不能直接当string使用
	// fmt.Println(a + " go") // 报错: invalid operation: a + " go" (mismatched types any and string)
	fmt.Println("***********************************")

	// 类型断言: 判断接口变量x中存入的值是不是T类型,是就按T类型取出来,写作value, ok := x.(T)
	// 是T类型: value为存入的值,类型为T,可以正常使用;ok为true
	// 不是T类型: value为T的零值,没有意义;ok为false
	str, ok := a.(string)
	fmt.Println(str+" go", ok) // print->hello go true
	num, ok := a.(int)
	fmt.Println(num, ok) // print->0 false
	// 常和if一起使用
	if age, ok := info["age"].(int); ok {
		fmt.Println(age + 1) // print->19
	}
	// 省略ok时,类型不符会panic,只在确定类型时使用
	fmt.Println(a.(string)) // print->hello
	// fmt.Println(a.(int)) // panic: interface conversion: interface {} is string, not int
	fmt.Println("***********************************")

	// 任何接口变量都可以使用类型断言,不只是any
	// 通过shape变量只能调用area(),断言为rect后才能访问rect的字段
	var s shape = rect{width: 2, height: 3}
	// fmt.Println(s.width) // 报错: s.width undefined (type shape has no field or method width)
	if r, ok := s.(rect); ok {
		fmt.Println(r.width, r.height) // print->2 3
	}
}
