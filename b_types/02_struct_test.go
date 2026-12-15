// 结构体

package b_types

import (
	"fmt"
	"testing"
)

// type name struct {}: 定义结构体类型
type person struct {
	name string
	age  int
}

// 含slice字段的结构体,用于演示不能用==比较
type team struct {
	name    string
	members []string
}

// Go没有构造函数,惯例是写一个newXxx函数,返回结构体指针
func newPerson(name string, age int) *person {
	return &person{name: name, age: age}
}

// 传结构体: 函数拿到的是整个结构体的副本,修改副本不影响调用方
func growUpByValue(p person) {
	p.age++
}

// 传结构体指针: 函数修改的就是调用方的结构体,同时也避免了拷贝整个结构体
func growUp(p *person) {
	p.age++ // 通过结构体指针访问字段时会自动解引用,等价于(*p).age++
}

func TestStruct(t *testing.T) {
	// 按字段名初始化(推荐),没写的字段为零值
	p1 := person{name: "Tom", age: 18}
	p2 := person{name: "Ann"}
	// 按字段顺序初始化: 必须写全所有字段
	p3 := person{"Jerry", 20}
	// 只声明不初始化,所有字段均为零值
	var p4 person
	// %+v: 输出结构体时带上字段名
	fmt.Printf("%v %+v\n", p1, p2) // print->{Tom 18} {name:Ann age:0}
	fmt.Printf("%v %+v\n", p3, p4) // print->{Jerry 20} {name: age:0}
	fmt.Println("***********************************")

	p1.age++
	fmt.Println(p1.name, p1.age) // print->Tom 19
	fmt.Println("***********************************")

	// 结构体是值类型: 赋值和传参都会拷贝整个结构体
	p5 := p1
	p5.age = 99
	fmt.Println(p1.age, p5.age) // print->19 99
	fmt.Println("***********************************")

	// 结构体指针的主要用途: 让函数能修改调用方的结构体
	growUpByValue(p1)
	fmt.Println(p1.age) // print->19
	growUp(&p1)
	fmt.Println(p1.age) // print->20

	// 输出结构体指针时前面带&
	pt := newPerson("Bob", 25)
	fmt.Printf("%+v\n", pt)  // print->&{name:Bob age:25}
	fmt.Printf("%+v\n", *pt) // print->{name:Bob age:25}
	fmt.Println("***********************************")

	// ==比较结构体: 逐个比较对应的字段,所有字段都相等才为true
	fmt.Println(p3 == person{name: "Jerry", age: 20}) // print->true
	fmt.Println(p3 == person{name: "Jerry", age: 21}) // print->false
	// 前提: 所有字段的类型都支持==(数字、string、bool、指针等)
	// fmt.Println(team{} == team{}) // 报错: invalid operation: team{} == team{} (struct containing []string cannot be compared)
}
