// error与nil指针

package d_errors

import (
	"fmt"
	"testing"
)

// 错误写法: 没有出错时fe为nil指针,但返回的error不等于nil
func validateBad(age int) error {
	var fe *fieldError // 指针的零值为nil
	if age < 0 {
		fe = &fieldError{field: "age", reason: "不能为负数"}
	}
	return fe
}

// 正确写法: 没有出错时直接return nil
func validateGood(age int) error {
	if age < 0 {
		return &fieldError{field: "age", reason: "不能为负数"}
	}
	return nil
}

func TestNilError(t *testing.T) {
	// 接口变量会记录存入的类型和值,只要记录了类型,即使值为nil,接口也不等于nil
	// return fe: 把*fieldError类型的nil指针存入error接口
	// err中类型为*fieldError,值为nil;因为有类型,所以err不等于nil,没有出错却被判断为出错
	err := validateBad(18)
	fmt.Println(err == nil) // print->false
	fmt.Printf("%T\n", err) // print->*d_errors.fieldError
	
	// err中类型和值都没有,所以err等于nil
	err = validateGood(18)
	fmt.Println(err == nil) // print->true
	fmt.Printf("%T\n", err) // print-><nil>
}
