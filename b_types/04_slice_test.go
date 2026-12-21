// 切片

package b_types

import (
	"fmt"
	"slices"
	"testing"
)

// 切片赋值和传参时复制的只是切片本身(指针+len+cap),和原切片共用底层数组,修改元素会互相影响
func setFirst(s []int) {
	s[0] = 100
}

func TestSlice(t *testing.T) {
	// 切片(slice)的类型写作[]T,数据存放在底层数组中,长度可变
	// len(长度): 当前元素个数;
	// cap(容量): 不更换底层数组时最多能放的元素个数
	//
	// 已知元素的值: 直接列出,len和cap都等于元素个数
	s1 := []int{1, 2, 3}
	// 只知道大小: make([]T, len, cap),元素为零值;cap省略时等于len
	s2 := make([]int, 2, 5)
	// 只声明: 值为nil(切片的零值),len和cap都为0,可以直接append
	var s3 []int
	fmt.Println(s1, len(s1), cap(s1))   // print->[1 2 3] 3 3
	fmt.Println(s2, len(s2), cap(s2))   // print->[0 0] 2 5
	fmt.Println(s3, len(s3), s3 == nil) // print->[] 0 true
	fmt.Println("***********************************")

	// s[low:high]: 截取索引[low, high)的元素;省略low表示0,省略high表示len(s)
	// 截取得到的新切片和原切片共用底层数组,修改会互相影响
	nums := []int{0, 1, 2, 3, 4}
	sub := nums[1:3]
	sub[0] = 100
	fmt.Println(sub, nums)          // print->[100 2] [0 100 2 3 4]
	fmt.Println(nums[:2], nums[3:]) // print->[0 100] [3 4]
	fmt.Println("***********************************")

	// append(s, elems...): 追加元素,必须用返回值重新赋值(s本身的len不变)
	s3 = append(s3, 1)
	s3 = append(s3, 2, 3)
	s3 = append(s3, s1...) // 追加另一个切片时加...展开
	fmt.Println(s3)        // print->[1 2 3 1 2 3]
	// 容量够时会覆盖原切片的元素
	x := []int{1, 2, 3, 4}
	y := x[:2]         // len为2,cap为4(cap从截取起点算到底层数组末尾)
	y = append(y, 100) // 容量够,写到x[2]的位置
	fmt.Println(x, y)  // print->[1 2 100 4] [1 2 100]
	// 容量不够时指向新数组,与原切片不再共享
	z := append(x, 5)
	z[0] = 0
	fmt.Println(x, z) // print->[1 2 100 4] [0 2 100 4 5]
	fmt.Println("***********************************")

	// copy(dst, src): 把src的元素复制到dst,得到互不影响的副本
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copy(dst, src)
	dst[0] = 100
	fmt.Println(src, dst) // print->[1 2 3] [100 2 3]
	fmt.Println("***********************************")

	setFirst(src)
	fmt.Println(src) // print->[100 2 3]
	fmt.Println("***********************************")

	// 浅复制: 复制struct时,只把struct自身的每个字段原样复制一份,不会复制字段指向的数据
	// members字段自身只是"指针+len+cap",复制后teamA和teamB的members指向同一个底层数组
	teamA := team{name: "A", members: []string{"tom", "ann"}}
	teamB := teamA
	teamB.name = "B"          // 改的是teamB自己的字段,不影响teamA
	teamB.members[0] = "bob"  // 改的是共用的底层数组,teamA也会变
	fmt.Println(teamA, teamB) // print->{A [bob ann]} {B [bob ann]}
	// 需要完全独立的副本时,要再单独复制slice字段,slices.Clone会创建新的底层数组
	teamC := teamA
	teamC.members = slices.Clone(teamA.members)
	teamC.members[0] = "jack"
	fmt.Println(teamA, teamC) // print->{A [bob ann]} {A [jack ann]}
	fmt.Println("***********************************")

	// 两个切片之间不能用==比较,只能和nil比较(判断是不是nil)
	// fmt.Println(src == dst) // 报错: invalid operation: src == dst (slice can only be compared to nil)
	// 比较两个切片的元素是否相同,用标准库的slices.Equal函数
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}
	fmt.Println(slices.Equal(a, b), a == nil) // print->true false
	// []int{}是空切片但不是nil,所以判断切片是否为空用len(s) == 0
	empty := []int{}
	fmt.Println(empty == nil, len(empty) == 0) // print->false true
}
