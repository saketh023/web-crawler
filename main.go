package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// store page content to a file
func save(link string, content []byte) {
	u, err := url.Parse(link)
	if err != nil {
		log.Fatal(err)
	}
	link = u.Host + u.Path
	// create directories according to the webpage path
	os.MkdirAll(link, 0777)

	if u.Path == "" {
		link += "/"
	}

	if strings.HasSuffix(link, "/") {
		link += "index.html"
	}

	fmt.Println("===> Save", link)

	// save file content from the webpage to the file
	os.WriteFile(link, content, 0777)
}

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
	save(link, bodyByte)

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
						!strings.HasPrefix(subLink, "https") {
						crawl(link + "/" + subLink)
					}
					break
				}
			}
		}
	}
}

func main() {
	// resp, err := http.Get("https://duckduckgo.com/?q=winget&ia=web")
	// if err != nil {
	// 	// handle error
	// }
	crawl("https://example.com")
}
