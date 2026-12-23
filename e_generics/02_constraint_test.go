// 泛型约束

package e_generics

import (
	"cmp"
	"fmt"
	"testing"
)

// 约束是接口,可以用|列出允许的类型: T只能是int或float64
// T只能使用所有列出类型都支持的运算,如int和float64都支持+
type number interface {
	int | float64
}

func sumOf[T number](s []T) T {
	var total T
	for _, v := range s {
		total += v // 约束改为any时报错: invalid operation: operator + not defined on total (variable of type T constrained by any)
	}
	return total
}

type score int

// ~int: 不仅包括int,还包括用type name int定义的类型,如score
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
	fmt.Println(sumOf([]int{1, 2, 3}))      // print->6
	fmt.Println(sumOf([]float64{1.5, 2.5})) // print->4
	// sumOf([]string{"a", "b"}) // 报错: string does not satisfy number (string missing in int | float64)
	// 列出类型的接口只能作为约束,不能作为变量的类型
	// var n number = 1 // 报错: cannot use type number outside a type constraint: interface contains type constraints
	fmt.Println("***********************************")

	// score和int是不同的类型: number只列出了int,所以不接受score,wideNumber中的~int接受
	// sumOf([]score{1, 2}) // 报错: score does not satisfy number (possibly missing ~ for int in number)
	fmt.Println(double(score(45))) // print->90
	fmt.Println("***********************************")

	fmt.Println(maxOf(3, 8, 5))       // print->8
	fmt.Println(maxOf("b", "c", "a")) // print->c
}
