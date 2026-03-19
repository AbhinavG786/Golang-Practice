package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main() {
	fmt.Println("Welcome to web request")
	// PerformGetRequest()
	// PerformPostRequest()
	performPostFormRequest()
}

func PerformGetRequest() {
	const myUrl = "http://localhost:8000/get"
	res,err:=http.Get(myUrl)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	fmt.Println("status code:",res.StatusCode)
	fmt.Println("Content length is:",res.ContentLength)

	var responseString strings.Builder
	dataBytes,_:=io.ReadAll(res.Body)
	bytecount,_:=responseString.Write(dataBytes)
	fmt.Println("Byte count is:",bytecount)
	fmt.Println("Response body:",string(dataBytes))
	fmt.Println("Response from string builder: ",responseString.String())

}

func PerformPostRequest(){
	const myUrl="http://localhost:8000/post"
	requestBody:=strings.NewReader(`
	{
	"coursename":"golang",
	"price":2000
	}
	`)

	res,err:=http.Post(myUrl,"application/json",requestBody)
	if err!=nil{
		panic(err)
	}
	databytes,_:=io.ReadAll(res.Body)
	fmt.Println("Response from server is:",string(databytes))
	fmt.Println("Status code is:",res.StatusCode)
	defer res.Body.Close()
}

func performPostFormRequest() {
const myUrl="http://localhost:8000/postform"

data:=url.Values{}
data.Add("firstname","Abhinav")
data.Add("lastname","Gupta")
res,err:=http.PostForm(myUrl,data)
if err!=nil{
	panic(err)
}
databytes,err:=io.ReadAll(res.Body)
if err!=nil{
	panic(err)
}
fmt.Println("Response from server is:",string(databytes))
defer res.Body.Close()
}