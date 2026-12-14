#### 参考资料

Go 语言之旅: https://go.dev/tour/
Go 官方实战教程: https://go.dev/doc/tutorial/
官方文档: go.dev/doc
标准库: pkg.go.dev/std

#### 学习路线

布局参考: D:\\core\\my\\RustStudy

参考RustStudy"字母前缀表示学习顺序、从基础到高级、从简单到复杂"的组织方式,但主题划分与代码组织遵循Go自身的特性和惯例,不照搬Rust的目录:

* a_basic--->基础: 变量与零值、常量与iota、基本类型与类型转换、函数(多返回值、可变参数)、流程控制(for/if/switch)、defer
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
- 每个可运行示例是一个独立目录,内含main.go(package main),如: a_basic/variable/main.go
- 运行: go run ./a_basic/variable
- 供import的package按Go惯例命名: 小写单词,不含下划线,如: g_packages_modules/mathx
- 测试按Go惯例写在被测代码同目录的xxx_test.go中,用go test运行
- 新增一级目录时同步更新README.md的目录
- 代码需通过gofmt格式化和go vet检查

#### 代码注释

- 代码注释尽可能使用中文,专业术语保留英文原文。中文注释使用英文半角标点,除有序列表标记和冒号外,标点与相邻中文之间不加空格;句尾不额外添加标点。
- 有序列表标记(如 `1.`、`2.`、`3.`、`1、`、`2、` 等)和冒号(`:`)后统一保留一个空格。
- 适度注释: 只说明Go的语法规则和易错点,不解释通用编程概念
- 注释不与Rust等其他语言对比
- 只注释当前主题涉及的概念,不提前引入后续主题的内容
- 有输出的语句在行尾用 `// print->输出内容` 标注
