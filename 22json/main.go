package main

import (
	"encoding/json"
	"fmt"
	
)

type course struct {
	Name     string   `json:"coursename"`
	Price    int      `json:"price"`
	Platform string   `json:"platform"`
	Password string   `json:"-"`
	Tags     []string `json:"tags,omitempty"`
}

func main() {
	fmt.Println("Welcome to JSON handling")
	// EncodeJson()
	DecodeJson()
}

func EncodeJson(){
	lcoCourses:=[]course{
		{"ReactJS Bootcamp",299,"learncodeonline.in","abc123",[]string{"web-dev","js"}},
		{"Angular Bootcamp",199,"learncodeonline.in","xyz123",[]string{"web-dev","js"}},
		{"VueJS Bootcamp",99,"learncodeonline.in","def123",nil},
	}

	finalJson, err := json.MarshalIndent(lcoCourses,"","\t")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n",finalJson)
}

func DecodeJson(){
	jsonDataFromWeb:=[]byte(`
	{
                "coursename": "ReactJS Bootcamp",
                "price": 299,
                "platform": "learncodeonline.in",
                "tags": [
                        "web-dev",
                        "js"
                ]
        }
	`)
	var lcoCourse course
	checkValid := json.Valid(jsonDataFromWeb)
	if checkValid {
		fmt.Println("JSON is valid")
		json.Unmarshal(jsonDataFromWeb,&lcoCourse)
		fmt.Printf("%#v\n",lcoCourse)
	} else {
		fmt.Println("JSON is not valid")
	}

	var myOnlineData map[string]interface{}
	fmt.Printf("%#v\n",myOnlineData)
	json.Unmarshal(jsonDataFromWeb,&myOnlineData)
	fmt.Printf("%#v\n",myOnlineData)

	for k,v:=range myOnlineData{
		fmt.Printf("Key is %v and value is %v and type is %T\n",k,v,v)
	}
}