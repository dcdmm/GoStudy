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
	// error是接口,接口变量保存了类型和值,两者都没有时才等于nil
	// validateBad返回的error中,类型为*fieldError,值为nil,所以不等于nil
	err := validateBad(18)
	fmt.Println(err != nil) // print->true
	fmt.Printf("%T\n", err) // print->*d_errors.fieldError
	// validateGood返回的error中,类型和值都没有,所以等于nil
	err = validateGood(18)
	fmt.Println(err != nil) // print->false
	fmt.Printf("%T\n", err) // print-><nil>
}
