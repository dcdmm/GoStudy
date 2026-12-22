// 嵌入(embedding)

package c_methods_interfaces

import (
	"fmt"
	"testing"
)

type user struct {
	name string
}

func (u user) greet() string {
	return "你好,我是" + u.name
}

func (u *user) rename(name string) {
	u.name = name
}

// 嵌入: 只写类型名,不写字段名,字段名就是类型名user
// 嵌入后,可以通过admin直接使用user的字段和方法
type admin struct {
	user
	level int
}

type guest struct {
	user
}

// guest和嵌入的user都有greet()时,g.greet()调用的是guest自己的,g.user.greet()调用的是user的
func (g guest) greet() string {
	return "访客: " + g.user.greet()
}

type greeter interface {
	greet() string
}

type renamer interface {
	rename(name string)
}

// 接口也可以嵌入接口: 相当于把greeter和renamer的方法合在一起
type greetRenamer interface {
	greeter
	renamer
}

func TestEmbedding(t *testing.T) {
	a := admin{name: "Tom", level: 1}
	// a.name相当于a.user.name
	fmt.Println(a.name, a.level) // print->Tom 1
	fmt.Println(a.user.name)     // print->Tom
	// 相当于a.user.rename("Jack")
	a.rename("Jack")             
	fmt.Println(a.greet())       // print->你好,我是Jack
	fmt.Println("***********************************")

	// 同名方法
	g := guest{name: "Ann"}
	fmt.Println(g.greet()) // print->访客: 你好,我是Ann
	fmt.Println("***********************************")

	// 嵌入不是继承: admin和user是两个不同的类型,不能把admin当作user使用
	// var u user = a // 报错: cannot use a (variable of struct type admin) as user value in variable declaration
	// 需要统一处理时用接口: admin通过嵌入获得了greet(),所以也实现了greeter
	greeters := []greeter{a, g}
	for _, v := range greeters {
		fmt.Println(v.greet()) // print->你好,我是Jack 访客: 你好,我是Ann
	}
	fmt.Println("***********************************")

	// 必须同时拥有greet和rename才实现了greetRenamer,rename是指针接收者,所以要用&
	var gr greetRenamer = &a
	gr.rename("Bob")
	fmt.Println(gr.greet()) // print->你好,我是Bob
}
