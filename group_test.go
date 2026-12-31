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
				{key: "Go", value: "1"},
				{key: "Java", value: "1"},
				{key: "Go", value: "1"},
			},
			want: map[string][]string{
				"Go":   {"1", "1"},
				"Java": {"1"},
			},
		},
		{
			name: "duplicate keys",
			pairs: []KeyValue{
				{key: "Go", value: "1"},
				{key: "Go", value: "2"},
				{key: "Go", value: "3"},
			},
			want: map[string][]string{
				"Go": {"1", "2", "3"},
			},
		},
		{
			name: "single pair",
			pairs: []KeyValue{
				{key: "Go", value: "1"},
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
				{key: "", value: "1"},
				{key: "", value: "2"},
			},
			want: map[string][]string{
				"": {"1", "2"},
			},
		},
		{
			name: "empty value",
			pairs: []KeyValue{
				{key: "Go", value: ""},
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
				{key: "Go", value: "1"},
				{key: "Java", value: "2"},
				{key: "Go", value: "3"},
			},
			want: map[string]string{
				"Go":   "4",
				"Java": "2",
			},
		},
		{
			name: "duplicate keys",
			pairs: []KeyValue{
				{key: "Go", value: "1"},
				{key: "Go", value: "2"},
				{key: "Go", value: "3"},
			},
			want: map[string]string{
				"Go": "6",
			},
		},
		{
			name: "single pair",
			pairs: []KeyValue{
				{key: "Go", value: "5"},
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
		{key: "Go", value: "1"},
		{key: "Java", value: "2"},
		{key: "Go", value: "3"},
		{key: "Go", value: "4"},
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
