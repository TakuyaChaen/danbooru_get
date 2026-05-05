/*
The MIT License (MIT)

Copyright (c) 2026/05/05 TakuyaChaen

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.

*/

package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

func fetchAndSave(urlStr string, folder string) error {
	// Parse URL
	u, err := url.Parse(urlStr)
	if err != nil {
		return err
	}

	// Extract file name from url
	filename := path.Base(u.Path)
	if filename == "" || filename == "/" {
		filename = "index.html"
	}

	// create folder if not exists
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		if err := os.MkdirAll(folder, 0755); err != nil {
			return err
		}
	}

	// save path
	savePath := filepath.Join(folder, filename)

	// do nothing if file exists
	if _, err := os.Stat(savePath); err == nil {
		return nil
	}

	// HTTP GET
	resp, err := http.Get(urlStr)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// read file result
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// write file
	if err := ioutil.WriteFile(savePath, body, 0644); err != nil {
		return err
	}

	return nil
}

func fetchAndExtractImage(url string) ([]string, error) {
	// HTTP GET
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// read http result
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// regex
	re := regexp.MustCompile(`source.+media=\"\(max.+srcset=\"(.+)\"`)
	matches := re.FindAllStringSubmatch(string(body), -1)

	// append result to array
	var results []string
	for _, m := range matches {
		if len(m) > 1 {
			results = append(results, m[1])
		}
	}

	return results, nil
}

func fetchAndExtractID(url string) ([]string, error) {
	// HTTP GET
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// get result
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// regex
	re := regexp.MustCompile(`href=\"\/posts\/([0-9].+?)\?`)
	matches := re.FindAllStringSubmatch(string(body), -1)

	// append result to array
	var results []string
	for _, m := range matches {
		if len(m) > 1 {
			fullURL := "https://danbooru.donmai.us/posts/" + m[1]
			results = append(results, fullURL)
		}
	}

	return results, nil
}

func buildDanbooruURL(tag string, page int) string {
	return fmt.Sprintf("https://danbooru.donmai.us/posts?tags=%s&page=%d", tag, page)
}

func main() {
	// check argument number
	if len(os.Args) < 4 {
		fmt.Println("argument: tag start_num end_num")
		fmt.Println("example: 1girl 1 10 ")
		return
	}

	tag := os.Args[1]

	// check second argument
	start, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("second argument must be number")
		return
	}

	// check third argument
	end, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Println("third argument must be number")
		return
	}

	if start > end {
		fmt.Println("start must be little than end")
		return
	}

	for i := start; i <= end; i++ {
		time.Sleep(200 * time.Millisecond)
		// get url
		url := buildDanbooruURL(tag, i)

		// get image html id
		results, err := fetchAndExtractID(url)
		if err != nil {
			fmt.Println("error:", err)
			return
		}

		for _, img_url := range results {

			// get image url
			result_img, err := fetchAndExtractImage(img_url)
			if err != nil {
				fmt.Println("error:", err)
				return
			}
			for _, file_url := range result_img {
				time.Sleep(200 * time.Millisecond)
				// get image file and save
				err := fetchAndSave(file_url, tag)
				if err != nil {
					fmt.Println("error:", err)
					return
				}
			}
		}
	}

}
