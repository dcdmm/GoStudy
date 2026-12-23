// 泛型函数

package e_generics

import (
	"fmt"
	"strconv"
	"testing"
)

// 泛型函数: 函数名后用[T constraint]声明类型参数T,调用时才确定T的具体类型
// constraint(约束)规定T可以是哪些类型,any表示任意类型
func lastOf[T any](s []T) (T, bool) {
	if len(s) == 0 {
		// 没有元素可返回时,返回T的零值
		// 不同类型的零值不同(int为0,string为""),不能直接写return 0,要用var声明得到
		var zero T
		return zero, false
	}
	return s[len(s)-1], true
}

// comparable: 内置约束,限定T必须是能用==和!=比较的类型,如int、string;slice、map、函数不能比较,不能作为T
func countOf[T comparable](s []T, target T) int {
	count := 0
	for _, v := range s {
		if v == target { // 约束改为any时报错: invalid operation: v == target (incomparable types in type set)
			count++
		}
	}
	return count
}

// 多个类型参数: T为原元素类型,R为转换后的元素类型
func mapSlice[T, R any](s []T, f func(T) R) []R {
	result := make([]R, 0, len(s))
	for _, v := range s {
		result = append(result, f(v))
	}
	return result
}

func emptySlice[T any](capacity int) []T {
	return make([]T, 0, capacity)
}

func TestGenericFunction(t *testing.T) {
	// 调用时根据参数自动推断T,不需要写出类型: 第1行T为int,第2行T为string
	fmt.Println(lastOf([]int{1, 2, 3}))     // print->3 true
	fmt.Println(lastOf([]string{"a", "b"})) // print->b true
	fmt.Println(lastOf([]int{}))            // print->0 false
	fmt.Println("***********************************")

	fmt.Println(countOf([]string{"a", "b", "a"}, "a")) // print->2
	fmt.Println("***********************************")

	// strconv.Itoa: 把int转换为string,这里T为int,R为string
	fmt.Printf("%q\n", mapSlice([]int{1, 2}, strconv.Itoa)) // print->["1" "2"]
	fmt.Println("***********************************")

	// 参数中没有用到T时无法推断,需要写明类型: name[type](args)
	s := emptySlice[string](5)
	fmt.Printf("%T %d\n", s, cap(s)) // print->[]string 5
	// bad := emptySlice(5) // 报错: in call to emptySlice, cannot infer T
}
