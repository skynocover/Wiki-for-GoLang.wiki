> 一般的for
```go
for i := x; i < y; i++ { sum += i}
```

> for取代while
```go
for sum1 < 10 { sum1 += sum1 }
```
> 使用range

```go
array :=[...]int{0,1,2,3,4,5}

for i, v :=range array{

fmt.Println(i,v)

}
```