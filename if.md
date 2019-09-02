> if可以在同一行宣告
```go
func sqrt(x float64) string { 
    if xx:=x ; xx < 0 { 
        return sqrt(-xx) + "i" } 
    return fmt.Sprint(math.Sqrt(x))
}
```