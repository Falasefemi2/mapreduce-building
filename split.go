package main

import (
	"errors"
)

var (
	ErrInvalidNumSplits = errors.New("num split cannot be zero or less than")
	ErrEmptyDocuments   = errors.New("document cannot be empty")
)

func SplitDocuments(documents []Document, numSplits int) ([][]Document, error) {
	if numSplits <= 0 {
		return nil, ErrInvalidNumSplits
	}

	if len(documents) == 0 {
		return nil, ErrEmptyDocuments
	}

	if numSplits > len(documents) {
		numSplits = len(documents)
	}

	splitSize := len(documents) / numSplits
	remainder := len(documents) % numSplits

	splits := make([][]Document, 0, numSplits)

	start := 0

	for i := 0; i < numSplits; i++ {
		size := splitSize

		if i < remainder {
			size++
		}

		end := start + size

		splits = append(splits, documents[start:end])
		start = end
	}

	return splits, nil
}
