# break

> 用於終止for switch select等等
> 可使用標籤 终止for

```go
L: //需放在for switch select的開始處  

for i < n {
    switch i {
    case 5:
        break L

    }
}
```
