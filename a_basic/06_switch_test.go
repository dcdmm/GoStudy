// switch分支

package a_basic

import (
	"fmt"
	"testing"
)

func TestSwitch(t *testing.T) {
	// case执行完自动结束,不需要break;一个case可以匹配多个值
	day := 6
	switch day {
	case 1, 2, 3, 4, 5:
		fmt.Println("weekday")
	case 6, 7:
		fmt.Println("weekend") // print->weekend
	default:
		fmt.Println("invalid")
	}

	// switch后不写表达式时,case写条件,从上往下执行第一个为true的case,等价于if/else if链
	score := 85
	switch {
	case score >= 90:
		fmt.Println("A")
	case score >= 80:
		fmt.Println("B") // print->B
	default:
		fmt.Println("C")
	}
}
