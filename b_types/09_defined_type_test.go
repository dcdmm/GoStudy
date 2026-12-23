// 自定义类型与类型别名

package b_types

import (
	"fmt"
	"testing"
)

// type name T: 以T为基础定义一个新类型,数据的存储方式和T相同,但和T是两个不同的类型
type userID int
type orderID int

// type name = T: 类型别名,只是T的另一个名字,和T是同一个类型
type number = int

func findByID(id userID) string {
	return fmt.Sprintf("用户%d", id)
}

func TestDefinedType(t *testing.T) {
	var uid userID = 10             // 字面量10没有固定类型,可以直接赋值
	fmt.Printf("%T %d\n", uid, uid) // print->b_types.userID 10
	n := 5
	// 新类型和原类型不能混用,需要先转换: T(value)
	// fmt.Println(uid + n) // 报错: invalid operation: uid + n (mismatched types userID and int)
	fmt.Println(uid + userID(n)) // print->15
	fmt.Println(int(uid) + n)    // print->15
	fmt.Println("***********************************")

	// 用途: 区分含义不同的数据,传错时编译报错
	fmt.Println(findByID(uid)) // print->用户10
	oid := orderID(20)
	// fmt.Println(findByID(oid)) // 报错: cannot use oid (variable of int type orderID) as userID value in argument to findByID
	fmt.Println(oid) // print->20
	fmt.Println("***********************************")

	// 别名和原类型是同一个类型,可以混用
	var m number = 1
	fmt.Println(m + n)    // print->6
	fmt.Printf("%T\n", m) // print->int
}
