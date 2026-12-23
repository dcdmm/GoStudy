// defer延迟执行

package a_basic

import (
	"fmt"
	"testing"
)

// defer: 在函数调用前加defer,这个调用不会立即执行,而是登记下来,等所在函数即将返回时再执行
// 多个defer按后进先出(LIFO)的顺序执行: 最先登记的最后执行
func deferOrder() {
	defer fmt.Print("defer1 ") // 第1个登记,最后执行
	defer fmt.Print("defer2 ") // 第2个登记,先于defer1执行
	fmt.Print("body ")         // 普通语句,立即执行
}

// 执行到defer这一行时,参数的值就被复制保存了(相当于写成defer fmt.Print("defer:", 1, " ")),之后修改x不影响defer
func deferArgs() {
	x := 1
	defer fmt.Print("defer:", x, " ") // 登记时x为1,参数就固定为1
	x = 2
	fmt.Print("x:", x, " ") // 立即执行,此时x为2
}

// return 1分三步: 
// // 1. 给返回值n赋值1 
// // 2. 执行defer 
// // 3. 返回n的当前值
// defer在返回之前执行,因此可以通过修改n来改变返回值
func deferResult() (n int) {
	defer func() {
		n = 100
	}() // defer后面必须是函数调用,所以匿名函数末尾要加()
	return 1
}

func TestDefer(t *testing.T) {
	deferOrder() // print->body defer2 defer1
	fmt.Println()

	deferArgs() // print->x:2 defer:1
	fmt.Println()

	fmt.Println(deferResult()) // print->100
}
