package main

import (
	"reflect"
	"slices"
	"testing"
)

func TestMapFunc(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
		want  []KeyValue
	}{
		{
			name:  "multiple words",
			key:   "document1",
			value: "Go is awesome Go",
			want: []KeyValue{
				{Key: "Go", Value: "1"},
				{Key: "is", Value: "1"},
				{Key: "awesome", Value: "1"},
				{Key: "Go", Value: "1"},
			},
		},
		{
			name:  "empty document",
			key:   "document2",
			value: "",
			want:  nil,
		},
		{
			name:  "repeated words",
			key:   "document3",
			value: "Go Go Go",
			want: []KeyValue{
				{Key: "Go", Value: "1"},
				{Key: "Go", Value: "1"},
				{Key: "Go", Value: "1"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MapFunc(tt.key, tt.value)

			if !slices.Equal(got, tt.want) {
				t.Errorf("MapFunc() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReduceFunc(t *testing.T) {
	tests := []struct {
		name   string
		key    string
		values []string
		want   string
	}{
		{
			name:   "three occurrences",
			key:    "Go",
			values: []string{"1", "1", "1"},
			want:   "3",
		},
		{
			name:   "one occurrence",
			key:    "H",
			values: []string{"1"},
			want:   "1",
		},
		{
			name:   "empty values",
			key:    "",
			values: []string{},
			want:   "0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReduceFunc(tt.key, tt.values)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReduceFunc() = %v, want %v", got, tt.want)
			}
		})
	}
}
