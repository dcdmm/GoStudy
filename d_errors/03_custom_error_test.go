// 自定义错误类型与errors.AsType

package d_errors

import (
	"errors"
	"fmt"
	"testing"
)

// 自定义错误类型: 实现Error() string的类型,可以用字段携带数据
type fieldError struct {
	field  string
	reason string
}

// 一般用指针接收者,返回时用&
func (e *fieldError) Error() string {
	return e.field + ": " + e.reason
}

// 返回值类型为error,而不是*fieldError
func checkAge(age int) error {
	if age < 0 {
		return &fieldError{field: "age", reason: "不能为负数"}
	}
	return nil
}

func register(age int) error {
	if err := checkAge(age); err != nil {
		return fmt.Errorf("注册失败: %w", err)
	}
	return nil
}

func TestCustomError(t *testing.T) {
	err := register(-1)
	fmt.Println(err) // print->注册失败: age: 不能为负数
	// err的类型是error接口,没有field字段,不能直接访问(要先用errors.AsType取出*fieldError,再访问它的field字段)
	// fmt.Println(err.field) // 报错: err.field undefined (type error has no field or method field)
	// value, ok := errors.AsType[T](err): 从err及其包装的错误中,取出类型为T的错误
	if fe, ok := errors.AsType[*fieldError](err); ok {
		fmt.Println(fe.field, fe.reason) // print->age 不能为负数
		// fe是从err中取出的原错误,err仍保留着它,所以errors.Is为true
		fmt.Println(errors.Is(err, fe)) // print->true
	}
}
