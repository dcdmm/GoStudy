// 自定义错误类型与errors.AsType

package d_errors

import (
	"errors"
	"fmt"
	"os"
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

// 返回值类型写error,不写*fieldError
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
	// fmt.Println(err.field) // 报错: err.field undefined (type error has no field or method field)
	// errors.AsType[T](err): 逐层查找类型为T的错误,返回该错误和是否找到(Go 1.26起支持)
	if fe, ok := errors.AsType[*fieldError](err); ok {
		fmt.Println(fe.field, fe.reason) // print->age 不能为负数
	}
	// 旧写法: var fe *fieldError; if errors.As(err, &fe) { ... }
	// 类型断言只判断err本身,不会逐层查找
	_, ok := err.(*fieldError)
	fmt.Println(ok) // print->false
	fmt.Println("***********************************")

	// os.ReadFile失败时返回*os.PathError
	_, err = os.ReadFile("no_such_file.txt")
	if pe, ok := errors.AsType[*os.PathError](err); ok {
		fmt.Println(pe.Op, pe.Path) // print->open no_such_file.txt
		fmt.Println(pe.Err)         // print->no such file or directory
	}
}
