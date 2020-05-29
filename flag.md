# flag

```go
package main

import (
  "fmt"
  "flag"
)

var (
  intflag int
  boolflag bool
  stringflag string
)

func init() {
  flag.IntVar(&intflag, "intflag", 0, "int flag value") //輸入的參數,flag名,預設值,提示值
  flag.BoolVar(&boolflag, "boolflag", false, "bool flag value")
  flag.StringVar(&stringflag, "stringflag", "default", "string flag value")
  flag.StringVar(&stringflag, "s", "default", "string flag value") //用設置相同的flag名來設定短command
}

func main() {
  flag.Parse() //使用parse來初始化已經定義的flag

  fmt.Println("int flag:", intflag)
  fmt.Println("bool flag:", boolflag)
  fmt.Println("string flag:", stringflag)
}

/*
int flag: 12
bool flag: true
string flag: test
*/

```

## 基本用法

```cmd
./main.exe -intflag 12 -boolflag 1

int flag: 12
bool flag: true
string flag: default
```

- 指定方式

```go
-name //只支援bool
-name=Jack
-name Jack //不支援bool
--name=Jack
--name Jack //不支援bool
```

## 補充

> go run main.go -intflag 12 -boolflag 1

使用go run 並輸入參數

> ./main.exe -h

使用-h來取得說明

> ./main.exe noflag -intflag 12

遇到沒有設定的noflag就會停止,因此-intflag不會執行
