// map

package b_types

import (
	"fmt"
	"maps"
	"testing"
)

// map作为参数时,函数拿到的map和调用方指向同一份数据,修改会影响调用方
func setScore(m map[string]int, name string, score int) {
	m[name] = score
}

func TestMap(t *testing.T) {
	// map[K]V: 键(key)类型为K、值(value)类型为V的哈希表
	// K必须是支持==的类型(查找时要比较key是否相等),常用string、int;slice、map不支持==,不能作key
	// var bad map[[]int]string // 报错: invalid map key type []int
	ages := map[string]int{
		"tom":  18,
		"jack": 20, // 分多行写时,最后一个元素后的逗号也不能省略
	}
	// 先创建空map,之后再添加: make(map[K]V)
	scores := make(map[string]int)
	fmt.Println(ages, len(ages))     // print->map[jack:20 tom:18] 2
	fmt.Println(scores, len(scores)) // print->map[] 0
	fmt.Println("***********************************")

	// m[key] = value: key不存在时添加,已存在时修改
	ages["lucy"] = 16
	ages["tom"] = 19
	// 读取不存在的key不会报错,返回值类型的零值
	fmt.Println(ages["tom"], ages["bob"]) // print->19 0
	// v, ok := m[key]: ok表示key是否存在,用来区分"key不存在"和"值恰好是零值"
	age, ok := ages["bob"]
	fmt.Println(age, ok) // print->0 false
	// 常见写法: 在if的初始化语句中取值并判断
	if age, ok := ages["jack"]; ok {
		fmt.Println("jack:", age) // print->jack: 20
	}
	// 常见写法: 利用"key不存在时返回零值"直接计数,不需要先判断key是否存在
	counts := make(map[string]int)
	for _, w := range []string{"a", "b", "a"} {
		counts[w]++
	}
	fmt.Println(counts) // print->map[a:2 b:1]

	// delete(m, key): 删除key,key不存在时什么也不做
	delete(ages, "lucy")
	fmt.Println(ages) // print->map[jack:20 tom:19]
	fmt.Println("***********************************")

	// for key, value := range m: 遍历顺序不固定,同一个map每次遍历的顺序都可能不同
	letters := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5}
	for i := range 5 {
		fmt.Printf("第%d次: ", i+1)
		for k, v := range letters {
			fmt.Printf("%s:%d ", k, v) // 每次顺序可能不同
		}
		fmt.Println()
	}
	// fmt打印map时会按key排序,所以打印结果是固定的
	fmt.Println(letters) // print->map[a:1 b:2 c:3 d:4 e:5]
	fmt.Println("***********************************")

	// map的零值是nil: 可以读取(返回零值),但写入会panic,所以使用前要用make或字面量初始化
	var nilMap map[string]int
	fmt.Println(nilMap == nil, nilMap["a"]) // print->true 0
	// nilMap["a"] = 1 // panic: assignment to entry in nil map
	fmt.Println("***********************************")

	// map变量保存的只是指向底层数据的引用,赋值和传参时复制的是引用,数据只有一份
	// 所以通过任何一个变量或函数参数修改,其他变量都能看到
	sameScores := scores // 没有创建新map,sameScores和scores是同一个map
	sameScores["tom"] = 90
	fmt.Println(scores) // print->map[tom:90]
	setScore(scores, "jack", 80)
	fmt.Println(scores) // print->map[jack:80 tom:90]
	fmt.Println("***********************************")

	// 值为struct时,m[key]取出的是struct的副本,修改副本不会改变map中的数据,所以Go禁止直接修改字段
	people := make(map[string]person)
	people["tom"] = person{name: "Tom", age: 18}
	// people["tom"].age = 19 // 报错: cannot assign to struct field people["tom"].age in map
	// 改法1: 取出副本,修改后整个放回map
	p := people["tom"]
	p.age = 19
	people["tom"] = p
	fmt.Println(people["tom"]) // print->{Tom 19}
	// 改法2: 值类型用指针,取出的是指针的副本,指向的仍是同一个struct,所以可以直接修改字段
	ptrPeople := make(map[string]*person)
	ptrPeople["tom"] = &person{name: "Tom", age: 18}
	ptrPeople["tom"].age = 19
	fmt.Println(*ptrPeople["tom"]) // print->{Tom 19}
	fmt.Println("***********************************")

	// 两个map之间不能用==比较,只能和nil比较(判断是不是nil)
	m1 := map[string]int{"a": 1, "b": 2}
	m2 := map[string]int{"b": 2, "a": 1}
	// fmt.Println(m1 == m2) // 报错: invalid operation: m1 == m2 (map can only be compared to nil)
	// 比较两个map的内容用标准库的maps.Equal: key和value都相同时为true,与书写顺序无关
	fmt.Println(maps.Equal(m1, m2), m1 == nil) // print->true false
	// map[string]int{}是空map但不是nil,所以判断map是否为空用len(m) == 0,不用m == nil
	emptyMap := map[string]int{}
	fmt.Println(emptyMap == nil, len(emptyMap) == 0) // print->false true
}
