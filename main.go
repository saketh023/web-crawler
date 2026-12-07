package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func crawl(link string){
	client := &http.Client{}

	req, err := http.NewRequest("GET", link, nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Add("User-Agent", `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`)
	resp, err := client.Do(req)
	if err != nil{
		log.Fatal(err)
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)

	fmt.Println(string(body))
}

func main() {
	// resp, err := http.Get("https://duckduckgo.com/?q=winget&ia=web")
	// if err != nil {
	// 	// handle error
	// }
	crawl("https://lite.duckduckgo.com/lite/?q=hello")
}
