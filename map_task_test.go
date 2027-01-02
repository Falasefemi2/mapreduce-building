package main

import (
	"reflect"
	"testing"
)

func TestExecuteMapTask(t *testing.T) {
	tests := []struct {
		name      string
		documents []Document
		mapFunc   MapFunction
		want      []KeyValue
	}{
		{
			name: "multiple documents",
			documents: []Document{
				{Key: "doc1", Value: "Go"},
				{Key: "doc2", Value: "Java"},
				{Key: "doc3", Value: "Python"},
				{Key: "doc4", Value: "Rust"},
				{Key: "doc5", Value: "C"},
				{Key: "doc6", Value: "C++"},
				{Key: "doc7", Value: "Ruby"},
			},
			mapFunc: MapFunc,
			want: []KeyValue{
				{Key: "Go", Value: "1"},
				{Key: "Java", Value: "1"},
				{Key: "Python", Value: "1"},
				{Key: "Rust", Value: "1"},
				{Key: "C", Value: "1"},
				{Key: "C++", Value: "1"},
				{Key: "Ruby", Value: "1"},
			},
		},
		{
			name: "single document",
			documents: []Document{
				{Key: "doc1", Value: "Go"},
			},
			mapFunc: MapFunc,
			want: []KeyValue{
				{Key: "Go", Value: "1"},
			},
		},
		{
			name: "empty document content",
			documents: []Document{
				{Key: "doc1", Value: ""},
			},
			mapFunc: MapFunc,
			want:    []KeyValue{},
		},
		{
			name:      "no documents",
			documents: []Document{},
			mapFunc:   MapFunc,
			want:      []KeyValue{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExecuteMapTask(tt.documents, tt.mapFunc)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExecuteMapTask() = %v, want %v", got, tt.want)
			}
		})
	}
}
