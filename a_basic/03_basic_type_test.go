// 基本类型与类型转换

package a_basic

import (
	"fmt"
	"strconv"
	"testing"
)

func TestBasicType(t *testing.T) {
	// 常用基本类型: bool、string、int、int8、int32、int64、float32、float64、byte(uint8的别名)、rune(int32的别名)
	// int大小随平台(64位系统为64位),整数一般用int
	var ok bool = true
	var str string = "Go"
	var i int = 42
	var i64 int64 = 42
	var f32 float32 = 1.5
	var f float64 = 3.9
	fmt.Println(ok, str, i, i64, f32, f) // print->true Go 42 42 1.5 3.9

	// 单引号表示字符,值为该字符在Unicode中的编号
	// byte(0~255)可存ASCII字符,rune可存任意Unicode字符(含中文)
	var by byte = 'a'
	var r rune = '中'
	fmt.Println(by, r) // print->97 20013
	// %c: 按字符输出
	fmt.Printf("%c %c\n", by, r) // print->a 中
	fmt.Printf("%T %T\n", by, r) // print->uint8 int32
	// var bad byte = '中' // 报错: cannot use '中' (untyped rune constant 20013) as byte value in variable declaration (overflows)

	// 类型转换: T(v);不同类型之间必须显式转换,int和int64也不能混用
	// fmt.Println(i + i64) // 报错: invalid operation: i + i64 (mismatched types int and int64)
	fmt.Println(int64(i) + i64) // print->84

	// 浮点数转整数直接截断小数部分
	fmt.Println(int(f), int(-f)) // print->3 -3

	// 整数溢出不报错,直接回绕
	var i8 int8 = 127
	i8++
	fmt.Println(i8) // print->-128

	// 数字与字符串互转用strconv: Itoa(int转string),Atoi(string转int)
	s := strconv.Itoa(i)
	n, _ := strconv.Atoi("123") // 第二个返回值是错误,先用_忽略
	fmt.Printf("%q %v\n", s, n) // print->"42" 123
	// s = string(i) // 报错: conversion from int to string yields a string of one rune, not a string of digits
}
