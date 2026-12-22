// error基本用法

package d_errors

import (
	"errors"
	"fmt"
	"strconv"
	"testing"
)

// 可能失败的函数,把error作为最后一个返回值: 成功时返回nil,失败时返回具体的错误
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("除数不能为0") // errors.New: 用固定文字创建error
	}
	return a / b, nil
}

func parseAge(s string) (int, error) {
	// strconv.Atoi: 把string转换为int,转换失败时返回error
	age, err := strconv.Atoi(s)
	if err != nil {
		return 0, err // 自己不处理时,把错误返回给调用者
	}
	if age < 0 {
		return 0, fmt.Errorf("年龄不能为负数: %d", age) // fmt.Errorf: 按格式创建error,用于错误信息中包含变量
	}
	return age, nil
}

func TestError(t *testing.T) {
	// 调用后先判断err: 不为nil表示失败
	result, err := divide(7, 2)
	if err != nil {
		fmt.Println("失败:", err)
		return
	}
	fmt.Println(result) // print->3
	// 只需要判断是否出错时,常和if写在一起
	if _, err := divide(1, 0); err != nil {
		fmt.Println("失败:", err) // print->失败: 除数不能为0
	}
	fmt.Println("***********************************")

	for _, s := range []string{"18", "abc", "-1"} {
		age, err := parseAge(s)
		if err != nil {
			fmt.Println("失败:", err) // print->失败: strconv.Atoi: parsing "abc": invalid syntax 失败: 年龄不能为负数: -1
			continue
		}
		fmt.Println(age) // print->18
	}
	fmt.Println("***********************************")

	// error是内置的接口,只有一个方法: type error interface { Error() string }
	// Error()返回错误信息,fmt打印error时会自动调用它
	_, err = divide(1, 0)
	fmt.Println(err.Error()) // print->除数不能为0
	fmt.Println(err)         // print->除数不能为0
}
