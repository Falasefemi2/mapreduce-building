package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func WriteIntermediateFiles(mapTaskID int, partitions [][]KeyValue, dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create intermediate directory: %w", err)
	}

	paths := make([]string, 0, len(partitions))

	for reducerID, partition := range partitions {
		filename := fmt.Sprintf("map-%d-reduce-%d.json1", mapTaskID, reducerID)
		path := filepath.Join(dir, filename)

		file, err := os.Create(path)
		if err != nil {
			return nil, fmt.Errorf("create intermediate file: %w", err)
		}

		encoder := json.NewEncoder(file)

		for _, pair := range partition {
			if err := encoder.Encode(pair); err != nil {
				file.Close()
				return nil, fmt.Errorf("encode intermediate record: %w", err)
			}
		}

		if err := file.Close(); err != nil {
			return nil, fmt.Errorf("close intermediate file: %w", err)
		}

		paths = append(paths, path)
	}

	return paths, nil
}

func ReadIntermediateFile(path string) ([]KeyValue, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open intermediate file: %w", err)
	}
	defer file.Close()

	pairs := make([]KeyValue, 0)
	decoder := json.NewDecoder(file)

	for {
		var pair KeyValue

		err := decoder.Decode(&pair)

		if err == io.EOF {
			return pairs, nil
		}

		if err != nil {
			return nil, fmt.Errorf("decode intermediate record: %w", err)
		}

		pairs = append(pairs, pair)
	}
}
