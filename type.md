
> 用來定義struct interface 等等
```go
type rectangle struct{ 
length int 
breadth int 
colot string 
} 

var rect1 = &rectangle{10,20,"red"} 
```

## 宣告

```go
type status bool //status及bool為不同類型

type boolean = bool //表示boolean及bool為同一類型
```

```go
func main() {
	type test map[int]string
	
	var testmap = test{1:"50"}
	
	log.Println(testmap) // map[1:50]
}
```


