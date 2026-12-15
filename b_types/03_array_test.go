// 数组

package b_types

import (
	"fmt"
	"testing"
)

func TestArray(t *testing.T) {
	// [n]T: 长度为n的T类型数组,长度固定;未赋值的元素为零值
	var a [3]int
	b := [3]int{1, 2, 3}
	// [...]T{...}: 长度由元素个数决定
	c := [...]string{"go", "rust"}
	fmt.Println(a, b, c, len(c)) // print->[0 0 0] [1 2 3] [go rust] 2
	fmt.Println("***********************************")

	b[0] = 100
	fmt.Println(b[0], b) // print->100 [100 2 3]
	// b[3] = 4 // 报错: invalid argument: index 3 out of bounds [0:3]
	fmt.Println("***********************************")

	// 长度是类型的一部分: [3]int和[4]int是不同的类型
	fmt.Printf("%T %T\n", b, c) // print->[3]int [2]string
	// var d [4]int = b // 报错: cannot use b (variable of type [3]int) as [4]int value in variable declaration
	fmt.Println("***********************************")

	// 数组是值类型: 赋值和传参都会拷贝整个数组
	e := b
	e[0] = 0
	fmt.Println(b, e) // print->[100 2 3] [0 2 3]
	// 元素类型支持==时,数组可用==逐个比较元素
	fmt.Println(b == e) // print->false
}
