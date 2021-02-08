# 變數
要宣告不同類型的變數要換行
```go
var u, v int 
var w bool

aa, bb int = 213, 21313

floatvalue float32

cc bool = true

ee = false //有初始值可以省略型別

value1 float64 = 1.1 //浮點數宣告

complexv = 1.2 + 15i //複數宣告

complexw = complex(3.2, 12)
```

## 初始化順序

> 依賴關係將影響初始化順序

```go
var x, y = a+1, 5 // 8 5
var a, b, c = b+1, c+1, y // 7 6 5
```

> y=5 c=y b=c+1 a=b+1 x=a+1

## 宣告陣列
```go
//宣告
x = [5]float64{33, 45, 69, 12, 76}
c := [...]int{4, 5, 6} // 可以省略長度而採用 `...` 的方式，Go 會自動根據元素個數來計算長度

//切片/slice
a = make([]string, 5, 5) 
//slice需要使用make才能使用 x1 = x[1:3]
//也可以直接宣告 

//append
arr := append(x1, 4, 5)
//第一個必須是切片 
//可以拓展陣列
```


