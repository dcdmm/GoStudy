// string与byte、rune

package b_types

import (
	"fmt"
	"testing"
	"unicode/utf8"
)

func TestString(t *testing.T) {
	// string是只读的字节序列,内容按UTF-8编码: 英文字符占1个字节,中文一般占3个字节
	s := "Go语言"
	// len(s)是字节数,不是字符数;字符数用utf8.RuneCountInString
	fmt.Println(len(s), utf8.RuneCountInString(s)) // print->8 4
	fmt.Println("***********************************")

	// s[i]: 取第i个字节(byte),不是第i个字符
	fmt.Println(s[0], s[2])  // print->71 232
	fmt.Printf("%c\n", s[0]) // print->G
	// s[low:high]: 按字节截取,得到的仍是string;从中文字符中间截断会得到乱码
	fmt.Println(s[:2], s[2:5]) // print->Go 语
	fmt.Printf("%q\n", s[:3])  // print->"Go\xe8"
	// string的内容不能修改
	// s[0] = 'g' // 报错: cannot assign to s[0] (neither addressable nor a map index expression)
	fmt.Println("***********************************")

	// for i, r := range s: 按字符遍历,每轮得到一个完整的字符
	// r是字符本身,类型为rune(%T显示为int32,因为rune是int32的别名)
	// i是该字符在s中的起始字节索引: "语"占2、3、4三个字节,所以下一个字符"言"的i是5
	for i, r := range s {
		fmt.Printf("%d:%c(%T) ", i, r, r) // print->0:G(int32) 1:o(int32) 2:语(int32) 5:言(int32)
	}
	fmt.Println()
	// 对比: 用索引s[i]是按字节遍历,得到的是byte(uint8),中文会被拆成3个字节
	for i := range len(s) {
		fmt.Printf("%d:%d(%T) ", i, s[i], s[i]) // print->0:71(uint8) 1:111(uint8) 2:232(uint8) 3:175(uint8) 4:173(uint8) 5:232(uint8) 6:168(uint8) 7:128(uint8)
	}
	fmt.Println()
	fmt.Println("***********************************")

	// []byte(s)、[]rune(s): 转成byte切片或rune切片,会复制数据,修改切片不影响原string
	bs := []byte(s)
	rs := []rune(s)
	fmt.Println(len(bs), len(rs)) // print->8 4
	// 修改字符串: 先转成[]rune(含中文时)或[]byte,修改后再用string()转回string
	rs[3] = '法'
	fmt.Println(string(rs), s) // print->Go语法 Go语言
	fmt.Println("***********************************")

	// +拼接字符串;==、<等按字节逐个比较
	greeting := "Hello, " + "Go"
	greeting += "!"
	fmt.Println(greeting)                                // print->Hello, Go!
	fmt.Println(greeting == "Hello, Go!", "abc" < "abd") // print->true true
	fmt.Println("***********************************")

	// 反引号表示原始字符串: 不处理转义字符,可以直接换行,常用于路径、正则、多行文本
	path := "C:\\new\\table" // 双引号字符串中\是转义符,\\表示一个\
	rawPath := `C:\new\table`
	fmt.Println(path == rawPath, rawPath) // print->true C:\new\table
}
