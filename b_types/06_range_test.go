// range遍历

package b_types

import (
	"fmt"
	"testing"
)

func TestRange(t *testing.T) {
	// for first, second := range x: 每轮得到两个值,含义取决于x的类型
	// slice和数组: 索引和元素;map: key和value
	// 只需要第一个值时省略second;只需要第二个值时first用_忽略
	nums := []int{10, 20, 30}
	for i := range nums {
		fmt.Print(i, " ") // print->0 1 2
	}
	fmt.Println()
	ages := map[string]int{"tom": 18, "jack": 20}
	for name := range ages {
		fmt.Print(name, " ") // print->tom jack(顺序不固定)
	}
	fmt.Println()
	fmt.Println("***********************************")

	// range每轮把元素赋值给p,相当于执行p := people[i]
	// 元素是struct时,赋值会复制整个struct,p是独立的副本,修改p不会改变slice中的元素
	people := []person{{name: "Tom", age: 18}, {name: "Ann", age: 20}}
	for _, p := range people {
		p.age++ // 只修改了副本
	}
	fmt.Println(people) // print->[{Tom 18} {Ann 20}]
	// 要修改slice中的元素,用people[i]直接访问元素本身
	for i := range people {
		people[i].age++
	}
	fmt.Println(people) // print->[{Tom 19} {Ann 21}]
	// 元素是指针时,复制的只是指针,p和ptrPeople[i]指向同一个struct,所以通过p修改会生效
	// 元素类型为*person时,{...}即&person{...}
	ptrPeople := []*person{{name: "Tom", age: 18}, {name: "Ann", age: 20}}
	for _, p := range ptrPeople {
		p.age++
	}
	fmt.Println(*ptrPeople[0], *ptrPeople[1]) // print->{Tom 19} {Ann 21}
	fmt.Println("***********************************")

	// 遍历map时可以用delete删除元素,常用于按条件过滤
	for name, age := range ages {
		if age < 20 {
			delete(ages, name)
		}
	}
	fmt.Println(ages) // print->map[jack:20]
}
