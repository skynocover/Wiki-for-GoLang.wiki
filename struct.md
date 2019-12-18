```go
type Vertex struct {

X, Y int

}

var (

v1 = Vertex{1, 2} 宣告並給值

v2 = Vertex{X: 1} Y:0 被省略

v3 = Vertex{} X:0 和 Y:0

p = &Vertex{1, 2} 类型为 *Vertex

)
```
----
## 結構化
```go
//點
type Point struct {
    X, Y int
}
//圓
type Circle struct {
    Center Point
    Radius int
}
//車輪
type Wheel struct {
    Circle Circle
    Spokes int
}
```
- 給值
```go
var w Wheel
w.Circle.Center.X = 8
w.Circle.Center.Y = 8
w.Circle.Radius = 5
w.Spokes = 20
```
給值過於煩瑣

### 讓結構體匿名
```go
type Circle struct {
    Point
    Radius int
}

type Wheel struct {
    Circle
    Spokes int
}
```
給值
```go
var w Wheel
w.X = 8            // 等同於 w.Circle.Point.X = 8
w.Y = 8            // 等同於 w.Circle.Point.Y = 8
w.Radius = 5       // 等同於 w.Circle.Radius = 5
w.Spokes = 20
```
- 另一種給值
```go
w = Wheel{
    Circle: Circle{
        Point:  Point{X: 8, Y: 8},
        Radius: 5,
    },
    Spokes: 20, //特別注意，最後一個成員結尾的逗點是必要的
}
//簡寫為一行
w = Wheel{Circle{Point{8, 8}, 5}, 20}
```


## 開發階段確認值
```go
type T struct {
    a int
    b float64
    c string
}
t := &T{ 7, -2.35, "I'm a string." }

fmt.Printf("%v\n", t)
fmt.Printf("%+v\n", t)
fmt.Printf("%#v\n", t)
```
- %v：單純把內容都印出來，會得到&{7 -2.35 I'm a string.}
- %+v：除了值以外，還有欄位名稱，得到&{a:7 b:-2.35 c:I'm a string.}
- %#v：可以得到最多資訊，連結構體的名稱、所在的函數都會一起印出，得到&main.T{a:7, b:-2.35, c:"I'm a string."}