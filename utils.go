package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

func (c *config) cleanInput(text string) []string {
	var xs []string

	for part := range strings.SplitSeq(strings.TrimSpace(text), " ") {
		if part != "" {
			xs = append(xs, strings.ToLower(part))
		}
	}

	return xs
}

func (c *config) FetchJSON(url string, target any) error {
	val, exists := c.cache.Get(url)
	if exists {
		err := json.Unmarshal(val, &target)
		return err
	}

	res, err := http.Get(url)
	if err != nil {
		log.Println(err)
		return err
	}
	defer res.Body.Close()

	val, err = io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	c.cache.Add(url, val)

	err = json.Unmarshal(val, &target)

	return err
}
