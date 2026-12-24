// 泛型类型

package e_generics

import (
	"fmt"
	"testing"
)

// 泛型结构体: 带类型参数的结构体,写作type name[T constraint] struct { fields }
// 指定T后就是普通结构体,如stack[int]的items是[]int
// 切片、map等也可以带类型参数,统称泛型类型
type stack[T any] struct {
	items []T
}

// 泛型类型的方法: 接收者写作stack[T],不需要重复写约束
func (s *stack[T]) push(v T) {
	s.items = append(s.items, v)
}

// 栈为空时,返回T的零值和false
func (s *stack[T]) pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	s.items = s.items[:last]
	return v, true
}

// 多个类型参数: K作为map的key,所以约束必须是comparable
type cache[K comparable, V any] struct {
	data map[K]V
}

// map的零值为nil,不能写入,因此通过newCache用make创建
func newCache[K comparable, V any]() *cache[K, V] {
	return &cache[K, V]{data: make(map[K]V)}
}

func (c *cache[K, V]) set(key K, value V) {
	c.data[key] = value
}

func (c *cache[K, V]) get(key K) (V, bool) {
	v, ok := c.data[key]
	return v, ok
}

func TestGenericType(t *testing.T) {
	// 必须指定T,不能只写stack
	var numbers stack[int]
	// var bad stack // 报错: cannot use generic type stack[T any] without instantiation
	numbers.push(1)
	numbers.push(2)
	// numbers.push("a") // 报错: cannot use "a" (untyped string constant) as int value in argument to numbers.push
	fmt.Println(numbers.pop()) // print->2 true
	fmt.Println(numbers.pop()) // print->1 true
	fmt.Println(numbers.pop()) // print->0 false
	fmt.Println("***********************************")

	// stack[int]和stack[string]是不同的类型,不能相互赋值
	words := stack[string]{items: []string{"a", "b"}}
	fmt.Printf("%T %T\n", numbers, words) // print->e_generics.stack[int] e_generics.stack[string]
	// numbers = words // 报错: cannot use words (variable of struct type stack[string]) as stack[int] value in assignment
	fmt.Println("***********************************")

	// newCache没有参数,无法推断K和V,需显式指定
	ages := newCache[string, int]()
	ages.set("Tom", 18)
	fmt.Println(ages.get("Tom"))   // print->18 true
	fmt.Println(ages.get("Jerry")) // print->0 false
}
