#### 参考资料

Go 语言之旅: https://go.dev/tour/
Go 官方实战教程: https://go.dev/doc/tutorial/
官方文档: go.dev/doc
标准库: pkg.go.dev/std

#### 学习路线

布局参考: D:\\core\\my\\RustStudy

参考RustStudy"字母前缀表示学习顺序、从基础到高级、从简单到复杂"的组织方式,但主题划分与代码组织遵循Go自身的特性和惯例,不照搬Rust的目录:

* a_basic--->基础: 变量与零值、常量与iota、基本类型与类型转换、流程控制(if/for/switch)、函数(多返回值、可变参数)、defer
* b_types--->复合类型: 指针、struct、array、slice、map、range、string/byte/rune、函数值与闭包
* c_methods_interfaces--->方法与接口: 值/指针接收者、接口、any、类型断言、type switch、嵌入(embedding)
* d_errors--->错误处理: error、自定义error、errors.Is/As、%w包装、panic/recover
* e_generics--->泛型: 类型参数、约束(constraint)、泛型类型
* f_concurrency--->并发: goroutine、channel、select、sync、context
* g_packages_modules--->包与模块: package、import、导出规则、internal、go.mod、依赖管理
* h_testing--->测试: testing、表格驱动测试、benchmark、example、fuzzing
* i_stdlib--->常用标准库: strings、strconv、time、slices/maps、os/io/bufio、encoding/json、net/http
* j_advanced--->高级: 反射、迭代器(range over func)等
* y_xxx--->第三方库学习

#### 目录与代码

- 根目录是单个Go module(go.mod),不再新建go.mod
- 一个知识点一个文件: 在一级目录下写xxx_test.go,内含一个TestXxx函数,如: a_basic/01_variable_test.go中的TestVariable
- 文件名加两位数字前缀表示学习顺序,如: 01_variable_test.go、02_constant_test.go
- 运行: go test -v -run '^TestVariable$' ./a_basic (需加-v才显示输出;^$避免匹配到同前缀的其他Test)
- 文件开头注释写明知识点名称,用中文描述,不只写关键字,如: for循环、switch分支
- package名与所在目录同名,如: package a_basic
- 同一目录下所有文件属于同一个package,包级标识符(变量、常量、类型、函数)不能重名,命名尽量具体,如: appVersion而不是version
- 必须作为独立程序运行的知识点(如os.Args、os.Exit、main退出对goroutine的影响、HTTP服务)才单独建目录,内含main.go(package main),运行: go run ./f_concurrency/xxx
- 需要被测代码时(如h_testing),被测代码写在同目录的普通.go文件中
- 供import的package按Go惯例命名: 小写单词,不含下划线,如: g_packages_modules/mathx
- 新增一级目录时同步更新README.md的目录
- 代码需通过gofmt格式化、go vet检查和gopls check(编辑器中无警告)

#### 代码注释

- 代码注释尽可能使用中文,专业术语保留英文原文。中文注释使用英文半角标点,除有序列表标记和冒号外,标点与相邻中文之间不加空格;句尾不额外添加标点。
- 有序列表标记(如 `1.`、`2.`、`3.`、`1、`、`2、` 等)和冒号(`:`)后统一保留一个空格。
- 注释精简: 读者已有其他语言基础,目标是尽快掌握Go,只点出Go特有的规则和常见易错点,不解释通用编程概念
- 只讲常用写法,冷门的用法和写法不介绍
- 代码能直接看懂的基本写法(如普通的if/else)不加注释
- 精简不等于省略: 代码中用到的Go概念和语法(如零值、%T等格式化动词)第一次出现时要说清楚是什么,一个概念尽量一句话说清楚
- 注释不与Rust等其他语言对比
- 只注释当前主题涉及的概念,不提前引入后续主题的内容
- 有输出的语句在行尾用 `// print->输出内容` 标注
- 同一个Test中不同示例之间打印分隔线 `fmt.Println("***********************************")`,分隔线不标注print->
- 注释中的语法格式用英文占位符,如: var name type = value
- 编译错误和go vet报错统一标注为"报错",使用原始信息(需实际编译验证),格式: `// 错误代码 // 报错: 原始信息`
