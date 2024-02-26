package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
)

/*
!!! !!! !!!
обратите внимание - в задании обязательно нужен отчет
делать его лучше в самом начале, когда вы видите уже узкие места, но еще не оптимизировалм их
так же обратите внимание на команду в параметром -http
перечитайте еще раз задание
!!! !!! !!!
*/
type User struct {
	Browsers []string `json:"browsers"`
	Company  string   `json:"company"`
	Country  string   `json:"country"`
	Email    string   `json:"email"`
	Job      string   `json:"job"`
	Name     string   `json:"name"`
	Phone    string   `json:"phone"`
}

var (
	r        = regexp.MustCompile("@")
	rAndroid = regexp.MustCompile("Android")
	rMSIE    = regexp.MustCompile("MSIE")
)

// вам надо написать более быструю оптимальную этой функции
func FastSearch(out io.Writer) {
	fmt.Fprintln(out, "found users:")

	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}

	seenBrowsers := make([]string, 0)
	uniqueBrowsers := 0

	users := make([]map[string]interface{}, 0)

	lineScanner := bufio.NewScanner(file)
	for lineScanner.Scan() {
		user := make(map[string]interface{})

		// fmt.Printf("%v %v\n", err, line)

		err := json.Unmarshal([]byte(lineScanner.Text()), &user)
		if err != nil {
			panic(err)
		}
		users = append(users, user)
	}

	for i, user := range users {

		isAndroid := false
		isMSIE := false

		browsers, ok := user["browsers"].([]interface{})
		if !ok {
			// log.Println("cant cast browsers")
			continue
		}

		for _, browseRaw := range browsers {
			var notSeenBefore bool = false
			browser, ok := browseRaw.(string)
			if !ok {
				continue
			} else {
				if rAndroid.MatchString(browser) {
					isAndroid = true
					notSeenBefore = true
				} else if rMSIE.MatchString(browser) {
					isMSIE = true
					notSeenBefore = true
				}
				for _, item := range seenBrowsers {
					if item == browser {
						notSeenBefore = false
					}
				}
				if notSeenBefore {
					// log.Printf("SLOW New browser: %s, first seen: %s", browser, user["name"])
					seenBrowsers = append(seenBrowsers, browser)
					uniqueBrowsers++
				}
			}
		}

		if !(isAndroid && isMSIE) {
			continue
		}

		email := r.ReplaceAllString(user["email"].(string), " [at] ")
		info := fmt.Sprintf("[%d] %s <%s>", i, user["name"], email)
		fmt.Fprintln(out, info)
	}
	fmt.Fprintln(out, "\nTotal unique browsers", len(seenBrowsers))
}
