// 泛型约束

package e_generics

import (
	"cmp"
	"fmt"
	"testing"
)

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

// 接口(类型): 一组类型,写作type name interface { type1 | type2 }
// 只能作为约束,不能声明变量(只有方法的接口两者都可以)
// T只能是其中的类型,且只能使用这些类型都支持的运算,如int和float64都支持+
type number interface {
	int | float64
}

// var n number = 1 // 报错: cannot use type number outside a type constraint: interface contains type constraints

func sumOf[T number](s []T) T {
	var total T
	for _, v := range s {
		total += v // 约束改为any时报错: invalid operation: operator + not defined on total (variable of type T constrained by any)
	}
	return total
}

type score int

// ~int: 包括int和以int为基础定义的类型(如score);不加~时只包括int
type wideNumber interface {
	~int | ~float64
}

func double[T wideNumber](v T) T {
	return v * 2
}

// cmp.Ordered: 标准库的约束,包括所有整数、浮点数、string,支持< <= > >=
func maxOf[T cmp.Ordered](first T, rest ...T) T {
	result := first
	for _, v := range rest {
		if v > result {
			result = v
		}
	}
	return result
}

func TestConstraint(t *testing.T) {
	fmt.Println(countOf([]string{"a", "b", "a"}, "a")) // print->2
	fmt.Println("***********************************")

	fmt.Println(sumOf([]int{1, 2, 3}))      // print->6
	fmt.Println(sumOf([]float64{1.5, 2.5})) // print->4
	// sumOf([]string{"a", "b"}) // 报错: string does not satisfy number (string missing in int | float64)
	fmt.Println("***********************************")

	// var n number = 1 // 报错: cannot use type number outside a type constraint: interface contains type constraints
	fmt.Println("***********************************")

	// sumOf的约束number写的是int,只包括int本身,因此T不能是score
	// sumOf([]score{1, 2}) // 报错: score does not satisfy number (possibly missing ~ for int in number)
	// double的约束wideNumber写的是~int,包括以int为基础定义的类型,因此T可以是score
	fmt.Println(double(score(45))) // print->90
	fmt.Println("***********************************")

	fmt.Println(maxOf(3, 8, 5))       // print->8
	fmt.Println(maxOf("b", "c", "a")) // print->c
}
