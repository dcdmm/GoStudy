// for循环

package a_basic

import (
	"fmt"
	"testing"
)

func TestFor(t *testing.T) {
	// Go只有for一种循环
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ") // print->0 1 2
	}
	fmt.Println()

	// for condition {}: 只写条件
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println(n) // print->128

	// for {}: 无限循环
	count := 0
	for {
		count++
		if count%2 == 0 {
			continue
		}
		if count > 5 {
			break
		}
		fmt.Print(count, " ") // print->1 3 5
	}
	fmt.Println()

	// for i := range n: i从0到n-1
	for i := range 3 {
		fmt.Print(i, " ") // print->0 1 2
	}
	fmt.Println()

	// for index, value := range collection: 每轮依次得到元素的索引和值;不需要索引时用_代替
	nums := []int{10, 20, 30}
	for i, v := range nums {
		fmt.Printf("%d:%d ", i, v) // print->0:10 1:20 2:30
	}
	fmt.Println()
	for _, v := range nums {
		fmt.Print(v, " ") // print->10 20 30
	}
	fmt.Println()
}
