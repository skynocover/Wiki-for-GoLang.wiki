## 將套件抓入src
  ``` go 
  go get github.com/syhlion/simplenum
  ```   
## 呼叫
  ```go
  simplenum.Round
  ```
- simplenum表示package的名稱,而不是GO文件的名稱
- Round的第一個字要大寫,不然沒辦法呼叫

## 使用mod管理

- 初始化 go mod init main
- main可以隨便打

- get到的包會放在$GOPATH/pkg/mod

  