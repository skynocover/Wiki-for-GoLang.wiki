```go

strings.Join([]string{"a","b"}, "-"),  //用來合併字串或在中間加入文字
// "a-b"   
 strings.Repeat("a", 5),   
// == "aaaaa"  
strings.Replace("aaaa", "a", "b", 2),  
// "bbaa"   



```

## contain
```go
strings.Contains("test", "es"),   
// true  
strings.ContainsAny("test","es & ab")
//true
strings.ContainsAny("","")
//false
strings.ContainsRune("test",'t')) //只能是字符
strings.ContainsRune("test",'Y')
```
## count
```go
strings.Count("cheese", "e") // 3
strings.Count("five", "")    // 5 
```
## index
```go
    strings.Index("NLT_abc", "abc") //4
    strings.Index("NLT_abc", "aaa") // -1
    strings.IndexAny("NLT_abc", "abc") // 4
    strings.IndexAny("NLT_abc", "abc") // -1
    strings.IndexRune("NLT_abc", 'b')) // 4
    strings.IndexRune("NLT_abc", 's')) // -1
    strings.LastIndex("go gopher", "go")) // 3
    strings.LastIndexAny("go gopher", "go")) // 4 跟上面的差別在於顯示最後一個字出現的位置
```

## 前綴及後綴
```go
strings.HasPrefix("test", "te"),   
// true   
strings.HasSuffix("test", "st"),  
// true  
```
## 大小寫轉換
```go
strings.ToLower("TEST"),
// "test"   
strings.ToUpper("test"),   
// "TEST" 
strings.Title("test the go lang") //開頭改大寫
//Test The Go Lang

```

## Equal
```go
strings.EqualFold("Go", "go")) //忽略大小寫
```

## split
```go
strings.Split("a,b,c", ","))
//[a b c]

strings.SplitAfter("/home/m_ta/src", "/")) 
//[ "home/" "m_ta/" "src"] 會把分割的字留下來

for i := 0; i < 7; i++ {
	fmt.Println(strings.SplitAfterN("#test#the#go#lang#!","#",i)) //可以切割成不同份
}
/*
[]
[#test#the#go#lang#!]
[# test#the#go#lang#!]
[# test# the#go#lang#!]
[# test# the# go#lang#!]
[# test# the# go# lang#!]
[# test# the# go# lang# !]
*/
strings.SplitN("#test#the#go#lang#!","#",5) //將#給分割掉
//[ test the go lang#!] 
```

## Trim
```go
str := "#test#the#go#lang#"
fmt.Println(strings.Trim(str,"#")) //若前後有#則去掉
//test#the#go#lang
fmt.Println(strings.TrimLeft(str,"#"))  
//test#the#go#lang#
fmt.Println(strings.TrimRight(str,"#")) 
//#test#the#go#lang
strings.TrimSpace("    #test  #the #go# lang#  ")  //去掉兩端的空格及換行
//#test  #the #go# lang# 
strings.TrimSuffix("testthegolang","lang") //去掉尾端的lang
//testthego
strings.TrimPrefix("testthegolang","tes") 
//tthegolang

str := "testthegolang"
	res := strings.TrimFunc(str, func(r rune) bool { //可以去掉頭或尾的字符
		if r == 't' || r == 'g' {
			return true
		} else {
			return false
		}
	})
fmt.Println(res)
//estthegolan
//也有TrimLeftFunc以及TrimRightFunc可以用,只配對最左邊或最右邊


```