// 错误包装(%w)与errors.Is

package d_errors

import (
	"errors"
	"fmt"
	"os"
	"testing"
)

// 需要让调用者判断是哪种错误时,把error定义为包级变量,命名以err开头(供其他包使用时以Err开头)
var errUserNotFound = errors.New("用户不存在")

func findUser(id int) (string, error) {
	if id != 1 {
		return "", errUserNotFound
	}
	return "Tom", nil
}

// 包装错误: 用fmt.Errorf给原错误加上说明,再返回给调用者
// %w: 显示原错误的文字,并保存原错误,供errors.Is判断
func loadUser(id int) (string, error) {
	name, err := findUser(id)
	if err != nil {
		return "", fmt.Errorf("加载用户%d失败: %w", id, err)
	}
	return name, nil
}

func TestWrapIs(t *testing.T) {
	// err是包装后的新error,里面保存着原错误errUserNotFound
	_, err := loadUser(2)
	fmt.Println(err) // print->加载用户2失败: 用户不存在
	// ==只比较err本身;errors.Is还会查找里面保存的错误,所以判断错误用errors.Is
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
