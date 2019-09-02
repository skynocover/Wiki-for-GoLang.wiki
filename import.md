> 可以在匯入的時候定義別名

```go
import io "fmt"

func main(){
	io.Println("Hello Golang")
}
```

> 可以在匯入時省略別名
```go
package main

import . "fmt"

func main(){
	Println("Hello Golang")
}
```