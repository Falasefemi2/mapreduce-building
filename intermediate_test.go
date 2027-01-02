package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestWriteIntermediateFiles(t *testing.T) {
	tests := []struct {
		name       string
		partitions [][]KeyValue
		want       [][]KeyValue
	}{
		{
			name: "multiple partitions",
			partitions: [][]KeyValue{
				{
					{Key: "Go", Value: "1"},
					{Key: "Java", Value: "1"},
				},
				{
					{Key: "Python", Value: "1"},
				},
			},
			want: [][]KeyValue{
				{
					{Key: "Go", Value: "1"},
					{Key: "Java", Value: "1"},
				},
				{
					{Key: "Python", Value: "1"},
				},
			},
		},
		{
			name: "empty partitions",
			partitions: [][]KeyValue{
				{},
				{},
			},
			want: [][]KeyValue{
				{},
				{},
			},
		},
		{
			name: "multiple key value pairs",
			partitions: [][]KeyValue{
				{
					{Key: "Go", Value: "1"},
					{Key: "Go", Value: "1"},
					{Key: "Java", Value: "1"},
				},
			},
			want: [][]KeyValue{
				{
					{Key: "Go", Value: "1"},
					{Key: "Go", Value: "1"},
					{Key: "Java", Value: "1"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			paths, err := WriteIntermediateFiles(0, tt.partitions, dir)
			if err != nil {
				t.Fatalf("WriteIntermediateFiles() error = %v", err)
			}

			if len(paths) != len(tt.partitions) {
				t.Fatalf(
					"expected %d files, got %d",
					len(tt.partitions),
					len(paths),
				)
			}

			for i, path := range paths {
				got, err := ReadIntermediateFile(path)
				if err != nil {
					t.Fatalf("ReadIntermediateFile() error = %v", err)
				}

				if !reflect.DeepEqual(got, tt.want[i]) {
					t.Errorf("partition %d: got %v, want %v", i, got, tt.want[i])
				}
			}
		})
	}
}

func TestReadIntermediateFile(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		createFile bool
		want       []KeyValue
		wantErr    bool
	}{
		{
			name:       "read existing file",
			content:    "{\"key\":\"Go\",\"value\":\"1\"}\n{\"key\":\"Java\",\"value\":\"1\"}\n",
			createFile: true,
			want: []KeyValue{
				{Key: "Go", Value: "1"},
				{Key: "Java", Value: "1"},
			},
		},
		{
			name:       "empty file",
			content:    "",
			createFile: true,
			want:       []KeyValue{},
		},
		{
			name:       "missing file",
			createFile: false,
			wantErr:    true,
		},
		{
			name:       "invalid JSON",
			content:    "{invalid json}\n",
			createFile: true,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "test.jsonl")

			if tt.createFile {
				err := os.WriteFile(path, []byte(tt.content), 0o644)
				if err != nil {
					t.Fatalf("failed to create test file: %v", err)
				}
			}

			got, err := ReadIntermediateFile(path)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("ReadIntermediateFile() error = %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
