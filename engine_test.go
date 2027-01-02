package main

import (
	"reflect"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name      string
		documents []Document
		want      map[string]string
	}{
		{
			name: "multiple documents",
			documents: []Document{
				{Key: "doc1", Value: "Go is awesome"},
				{Key: "doc2", Value: "Go is powerful"},
				{Key: "doc3", Value: "Go is fast"},
			},
			want: map[string]string{
				"Go":       "3",
				"is":       "3",
				"awesome":  "1",
				"powerful": "1",
				"fast":     "1",
			},
		},
		{
			name:      "single document",
			documents: []Document{},
			want:      map[string]string{},
		},
		{
			name:      "repeated words",
			documents: []Document{},
			want:      map[string]string{},
		},
		{
			name:      "empty content",
			documents: []Document{},
			want:      map[string]string{},
		},
		{
			name:      "no documents",
			documents: []Document{},
			want:      map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Run(tt.documents, MapFunc, ReduceFunc)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Run() = %v, want %v", got, tt.want)
			}
		})
	}
}
