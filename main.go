package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func crawl(link string) {
	client := &http.Client{}

	req, err := http.NewRequest("GET", link, nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Add("User-Agent", `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36`)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()
	bodyByte, err := io.ReadAll(resp.Body)

	body := string(bodyByte)
	fmt.Println("==================> ", link)

	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.DataAtom == atom.A {
			for _, a := range n.Attr {
				if a.Key == "href" {
					subLink := a.Val

					if !strings.HasPrefix(subLink, "#") &&
					   !strings.HasPrefix(subLink, "/") &&
					   !strings.HasPrefix(subLink, "https"){
						crawl(link + "/" + subLink)
					}
					break
				}
			}
		}
	}

	// fmt.Println(string(body))
}

func main() {
	// resp, err := http.Get("https://duckduckgo.com/?q=winget&ia=web")
	// if err != nil {
	// 	// handle error
	// }
	crawl("https://wingram.org")
}
