package main

import (
	"strconv"
	"strings"
)

type KeyValue struct {
	key   string
	value string
}

func MapFunc(key string, value string) []KeyValue {
	var results []KeyValue

	words := strings.Fields(value)

	for _, word := range words {
		results = append(results, KeyValue{
			key:   word,
			value: "1",
		})
	}

	return results
}

func ReduceFunc(key string, values []string) string {
	total := 0

	for _, value := range values {
		count, err := strconv.Atoi(value)
		if err != nil {
			continue
		}
		total += count
	}
	return strconv.Itoa(total)
}
