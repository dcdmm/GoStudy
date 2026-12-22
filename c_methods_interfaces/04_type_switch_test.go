// type switch(类型分支)

package c_methods_interfaces

import (
	"fmt"
	"testing"
)

// type switch: 依次判断接口变量x中存入的值是哪种类型,写作switch v := x.(type) { case T: ... }
// 相当于连续做多次类型断言;.(type)只能写在switch中
// fmt.Sprintf: 按格式生成字符串并返回,不输出
func describeValue(x any) string {
	switch v := x.(type) {
	case nil: // x为nil,没有存入任何值
		return "nil"
	case int: // 只写一个类型时,v就是该类型,这里v是int,可以直接计算
		return fmt.Sprintf("int, 加1后为%d", v+1)
	case string: // 这里v是string
		return fmt.Sprintf("string, 长度为%d", len(v))
	case float32, float64: // 写多个类型时,无法确定是哪一个,v的类型和x相同,这里是any
		// return fmt.Sprint(v + 1) // 报错: invalid operation: v + 1 (mismatched types any and untyped int)
		return fmt.Sprintf("浮点数%v", v)
	case shape: // 也可以写接口: 存入的类型实现了shape就匹配,这里v是shape
		return fmt.Sprintf("shape, 面积为%v", v.area())
	default: // 以上都不匹配,v的类型和x相同
		return fmt.Sprintf("其他类型%T", v)
	}
}

func TestTypeSwitch(t *testing.T) {
	fmt.Println(describeValue(nil))                       // print->nil
	fmt.Println(describeValue(10))                        // print->int, 加1后为11
	fmt.Println(describeValue("hello"))                   // print->string, 长度为5
	fmt.Println(describeValue(1.5))                       // print->浮点数1.5
	fmt.Println(describeValue(rect{width: 2, height: 3})) // print->shape, 面积为6
	fmt.Println(describeValue(true))                      // print->其他类型bool
}
