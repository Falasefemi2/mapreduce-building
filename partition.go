package main

import (
	"errors"
	"hash/fnv"
)

var ErrInvalidNumReducers = errors.New("number of reducers must be greater than zero")

func PartitionKey(key string, numReducers int) (int, error) {
	if numReducers <= 0 {
		return 0, ErrInvalidNumReducers
	}

	hash := fnv.New32a()

	_, err := hash.Write([]byte(key))
	if err != nil {
		return 0, err
	}

	partition := hash.Sum32() % uint32(numReducers)
	return int(partition), nil
}
