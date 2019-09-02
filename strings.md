```go

strings.Contains("test", "es"),   
// true  
  
strings.Count("test", "t"),  
// 2 

strings.HasPrefix("test", "te"),   
// true  
 
strings.HasSuffix("test", "st"),  
// true 
 
 strings.Index("test", "e"),   
// 1 

strings.Join([]string{"a","b"}, "-"),  //用來合併字串或在中間加入文字
// "a-b"  
 
 strings.Repeat("a", 5),   
// == "aaaaa" 
 
strings.Replace("aaaa", "a", "b", 2),  
// "bbaa"  
 
strings.Split("a-b-c-d-e", "-"),   
// []string{"a","b","c","d","e"}  
 
strings.ToLower("TEST"),   
// "test"  
 
strings.ToUpper("test"),   
// "TEST" 
```