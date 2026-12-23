// panic与recover

package d_errors

import (
	"fmt"
	"testing"
)

func causePanic() {
	defer fmt.Println("defer仍会执行")
	// panic(value): 当前函数立即停止,后面的代码不再执行,但已注册的defer仍会执行
	// 然后调用它的函数也同样停止并执行defer,逐层向上,直到被recover拦截;一直没有拦截时程序崩溃退出
	panic("严重错误")
}

// recover(): 停止panic的传播,返回panic的值;没有发生panic时返回nil
// 只有在defer的函数中调用才有效
func runSafely() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("捕获:", r)
		}
	}()
	causePanic()
	fmt.Println("不会执行") // causePanic发生panic,后面的代码不再执行
}

// 把panic转换为error: 索引越界时不崩溃,而是返回error
// panic后只有defer会执行,所以在defer中给命名返回值err赋值
func elementAt(s []int, i int) (value int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("读取失败: %v", r)
		}
	}()
	return s[i], nil // 索引越界时在这里panic
}

func TestPanicRecover(t *testing.T) {
	// panic只用于程序本身有bug等无法继续的情况,可预料的失败(如文件不存在、输入有误)应返回error
	runSafely()                       // print->defer仍会执行\n捕获: 严重错误
	fmt.Println("runSafely之后的代码正常执行") // print->runSafely之后的代码正常执行
	fmt.Println("***********************************")

	value, err := elementAt([]int{1, 2, 3}, 1)
	fmt.Println(value, err) // print->2 <nil>
	value, err = elementAt([]int{1, 2, 3}, 5)
	fmt.Println(value, err) // print->0 读取失败: runtime error: index out of range [5] with length 3
}
