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
				{key: "doc1", value: "Go"},
				{key: "doc2", value: "Java"},
				{key: "doc3", value: "Python"},
				{key: "doc4", value: "Rust"},
				{key: "doc5", value: "C"},
				{key: "doc6", value: "C++"},
				{key: "doc7", value: "Ruby"},
			},
			mapFunc: MapFunc,
			want: []KeyValue{
				{key: "Go", value: "1"},
				{key: "Java", value: "1"},
				{key: "Python", value: "1"},
				{key: "Rust", value: "1"},
				{key: "C", value: "1"},
				{key: "C++", value: "1"},
				{key: "Ruby", value: "1"},
			},
		},
		{
			name: "single document",
			documents: []Document{
				{key: "doc1", value: "Go"},
			},
			mapFunc: MapFunc,
			want: []KeyValue{
				{key: "Go", value: "1"},
			},
		},
		{
			name: "empty document content",
			documents: []Document{
				{key: "doc1", value: ""},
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
