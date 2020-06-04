package main

import (
	"fmt"
	"encoding/json"
)

func main() {
	data := []byte(`{"cId" : "A" , "cType" : "English" , "saddr" : { "hsnId" : "C" , "addr" : "中正路12號" } , "persons" : [{"id" : 1 , "name" : "Daniel"},{"id" : 2 , "name" : "Allen"},{"id" : 3 , "name" : "Sam"}]}`)
	var jsonObj map[string]interface{}
	json.Unmarshal([]byte(data), &jsonObj) //將解譯過的資料放至於jsonObj

	classID := jsonObj["cId"].(string)
	fmt.Println(classID)

	studentsAddr := jsonObj["saddr"].(map[string]interface{}) //巢狀map
	hsnID := studentsAddr["hsnId"].(string)
	fmt.Println(hsnID)

	persons := jsonObj["persons"].([]interface{})
	for _, p := range persons {
		person := p.(map[string]interface{})
		id := int(person["id"].(float64))
		name := person["name"].(string)
		fmt.Printf("%d , %v \n", id, name)
	}
}