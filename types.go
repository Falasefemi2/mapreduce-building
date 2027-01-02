package main

import (
	"strconv"
	"strings"
)

type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Document struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type (
	MapFunction    func(key string, value string) []KeyValue
	ReduceFunction func(key string, values []string) string
)

func MapFunc(key string, value string) []KeyValue {
	var results []KeyValue

	for word := range strings.FieldsSeq(value) {
		results = append(results, KeyValue{
			Key:   word,
			Value: "1",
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
