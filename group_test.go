package main

import (
	"reflect"
	"strconv"
	"testing"
)

func TestGroupByKey(t *testing.T) {
	tests := []struct {
		name  string
		pairs []KeyValue
		want  map[string][]string
	}{
		{
			name: "multiple keys",
			pairs: []KeyValue{
				{Key: "Go", Value: "1"},
				{Key: "Java", Value: "1"},
				{Key: "Go", Value: "1"},
			},
			want: map[string][]string{
				"Go":   {"1", "1"},
				"Java": {"1"},
			},
		},
		{
			name: "duplicate keys",
			pairs: []KeyValue{
				{Key: "Go", Value: "1"},
				{Key: "Go", Value: "2"},
				{Key: "Go", Value: "3"},
			},
			want: map[string][]string{
				"Go": {"1", "2", "3"},
			},
		},
		{
			name: "single pair",
			pairs: []KeyValue{
				{Key: "Go", Value: "1"},
			},
			want: map[string][]string{
				"Go": {"1"},
			},
		},
		{
			name:  "empty input",
			pairs: []KeyValue{},
			want:  map[string][]string{},
		},
		{
			name: "empty key",
			pairs: []KeyValue{
				{Key: "", Value: "1"},
				{Key: "", Value: "2"},
			},
			want: map[string][]string{
				"": {"1", "2"},
			},
		},
		{
			name: "empty value",
			pairs: []KeyValue{
				{Key: "Go", Value: ""},
			},
			want: map[string][]string{
				"Go": {""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GroupByKey(tt.pairs)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GroupByKey() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestExecuteReduceTask(t *testing.T) {
	tests := []struct {
		name  string
		pairs []KeyValue
		want  map[string]string
	}{
		{
			name: "multiple keys",
			pairs: []KeyValue{
				{Key: "Go", Value: "1"},
				{Key: "Java", Value: "2"},
				{Key: "Go", Value: "3"},
			},
			want: map[string]string{
				"Go":   "4",
				"Java": "2",
			},
		},
		{
			name: "duplicate keys",
			pairs: []KeyValue{
				{Key: "Go", Value: "1"},
				{Key: "Go", Value: "2"},
				{Key: "Go", Value: "3"},
			},
			want: map[string]string{
				"Go": "6",
			},
		},
		{
			name: "single pair",
			pairs: []KeyValue{
				{Key: "Go", Value: "5"},
			},
			want: map[string]string{
				"Go": "5",
			},
		},
		{
			name:  "empty input",
			pairs: []KeyValue{},
			want:  map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExecuteReduceTask(tt.pairs, ReduceFunc)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExecuteReduceTask() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestExecuteReduceTaskWithCustomReducer(t *testing.T) {
	countValues := func(key string, values []string) string {
		return strconv.Itoa(len(values))
	}

	pairs := []KeyValue{
		{Key: "Go", Value: "1"},
		{Key: "Java", Value: "2"},
		{Key: "Go", Value: "3"},
		{Key: "Go", Value: "4"},
	}

	got := ExecuteReduceTask(pairs, countValues)
	want := map[string]string{
		"Go":   "3",
		"Java": "1",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("ExecuteReduceTask() = %#v, want %#v", got, want)
	}
}
