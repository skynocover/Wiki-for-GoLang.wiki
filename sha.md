# sha 

## sha256

```go
// Sha256 ...
func Sha256(str string) string {
	hash := sha256.New()
	hash.Write([]byte(str))

	return hex.EncodeToString(hash.Sum(nil))
}
```

## Md5

```go
// Md5 ...
func Md5(str string) string {
	hash := md5.New()
	hash.Write([]byte(str))

	return hex.EncodeToString(hash.Sum(nil))
}
```