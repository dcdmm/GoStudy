// 自定义类型与枚举

package b_types

import (
	"fmt"
	"testing"
)

// type name T: 以T为基础定义一个新类型,数据的存储方式和T相同,但和T是两个不同的类型
type meter int

// 枚举: 一个值只能从固定的几个选项中选择,如订单状态只有待支付、已支付、已发货
// Go没有enum关键字,用"新类型+一组该类型的常量"表示
type orderStatus int

const (
	statusPending orderStatus = iota // 0,待支付
	statusPaid                       // 1,已支付(省略时沿用上一行的类型和iota)
	statusShipped                    // 2,已发货
)

// 参数类型用orderStatus而非int,可避免误传int变量
func describeStatus(s orderStatus) string {
	switch s {
	case statusPending:
		return "待支付"
	case statusPaid:
		return "已支付"
	case statusShipped:
		return "已发货"
	default:
		return "未知状态"
	}
}

func TestCustomTypeEnum(t *testing.T) {
	// 10是无类型常量,可直接赋值给meter
	var m meter = 10
	fmt.Printf("%T %d\n", m, m) // print->b_types.meter 10
	n := 5
	// n的类型是int,需要先转换为meter: T(value)
	// fmt.Println(m + n) // 报错: invalid operation: m + n (mismatched types meter and int)
	fmt.Println(m + meter(n)) // print->15
	fmt.Println("***********************************")

	s := statusPaid
	fmt.Println(s, describeStatus(s)) // print->1 已支付
	// n的类型是int,不能作为orderStatus传入
	// fmt.Println(describeStatus(n)) // 报错: cannot use n (variable of type int) as orderStatus value in argument to describeStatus
	// 编译器不检查枚举值是否有效,需用default处理无效值
	fmt.Println(describeStatus(100)) // print->未知状态
	fmt.Println("***********************************")

	// type name = T(多了=): 类型别名,只是T的另一个名字,和T是同一个类型,可以混用
	type integer = int
	var i integer = 1
	fmt.Println(i + n) // print->6
}
