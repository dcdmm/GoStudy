// 错误包装(%w)与errors.Is

package d_errors

import (
	"errors"
	"fmt"
	"os"
	"testing"
)

// 需要让调用者判断是哪种错误时,把error定义为包级变量,命名以err开头(供其他包使用时以Err开头)
// errors.New每次都会返回新的错误对象(文字相同也不相等)
var errUserNotFound = errors.New("用户不存在")

func findUser(id int) (string, error) {
	if id != 1 {
		return "", errUserNotFound
	}
	return "Tom", nil
}

// 包装错误: fmt.Errorf会创建一个新的error,内容为说明加原错误的文字,原错误本身不会被修改
// %w: 显示原错误的文字,并保存原错误,供errors.Is判断
func loadUser(id int) (string, error) {
	name, err := findUser(id)
	if err != nil {
		return "", fmt.Errorf("加载用户%d失败: %w", id, err)
	}
	return name, nil
}

func TestWrapIs(t *testing.T) {
	// err是loadUser用%w包装errUserNotFound得到的新error
	_, err := loadUser(2)
	fmt.Println(err) // print->加载用户2失败: 用户不存在
	// ==判断是不是同一个error: err是新创建的,和errUserNotFound不是同一个
	// errors.Is还会查找err里面保存的原错误,所以判断是哪种错误使用errors.Is
	fmt.Println(err == errUserNotFound)          // print->false
	fmt.Println(errors.Is(err, errUserNotFound)) // print->true
	fmt.Println("***********************************")

	// %v只把原错误的文字拼接进来,不保存原错误,因此errors.Is返回false
	err = fmt.Errorf("加载失败: %v", errUserNotFound)
	fmt.Println(err)                             // print->加载失败: 用户不存在
	fmt.Println(errors.Is(err, errUserNotFound)) // print->false
	fmt.Println("***********************************")

	// 标准库也有类似errUserNotFound的错误变量,同样用errors.Is判断,常用的有:
	// os.ErrNotExist: 文件或目录不存在,源码: ErrNotExist = errors.New("file does not exist")
	_, err = os.ReadFile("no_such_file.txt")
	fmt.Println(err) // print->open no_such_file.txt: no such file or directory
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("文件不存在,使用默认配置")
	}
}
