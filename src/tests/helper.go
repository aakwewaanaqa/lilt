package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func RandomVerse() (verse string) {
	const (
		host     = "https://bible-api.com"
		endpoint = "/data/web/random"
	)

	var (
		client  = &http.Client{}
		req     *http.Request
		rsp     *http.Response
		err     error
		rspData []byte
		rspDto  struct {
			RandomVerse struct {
				Book    string `json:"book"`
				Chapter int    `json:"chapter"`
				Verse   int    `json:"verse"`
				Text    string `json:"text"`
			} `json:"random_verse"`
		}
	)

	req, err = http.NewRequest("GET", host+endpoint, nil)
	if err != nil {
		panic(err)
	}

	req.Header.Set("Accept", "application/json")
	rsp, err = client.Do(req)
	if err != nil {
		panic(err)
	}

	defer rsp.Body.Close()

	rspData, err = io.ReadAll(rsp.Body)
	if err != nil {
		panic(err)
		return
	}

	err = json.Unmarshal(rspData, &rspDto)
	if err != nil {
		panic(err)
		return
	}

	verse = fmt.Sprintln(
		fmt.Sprintf("[%s%d:%d]",
			rspDto.RandomVerse.Book,
			rspDto.RandomVerse.Chapter,
			rspDto.RandomVerse.Verse),
		rspDto.RandomVerse.Text)
	return
}

func NoError(err error) {
	if err != nil {
		panic(err)
	}
}

func AssertContains(s string, substr string) {
	if !strings.Contains(s, substr) {
		panic(fmt.Sprintf("string %s does not contain %s", s, substr))
	}
}

func AssertNotContains(s string, substr string) {
	if strings.Contains(s, substr) {
		panic(fmt.Sprintf("string %s contains %s", s, substr))
	}
}
