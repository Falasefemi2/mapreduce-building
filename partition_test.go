package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestPartitionKey(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		reducers int
		want     int
		wantErr  error
	}{
		{
			name:     "valid key",
			key:      "Go",
			reducers: 3,
			want:     1,
			wantErr:  nil,
		},
		{
			name:     "invalid number of reducers",
			key:      "Go",
			reducers: 0,
			want:     0,
			wantErr:  ErrInvalidNumReducers,
		},
		{
			name:     "empty key",
			key:      "",
			reducers: 3,
			want:     1,
			wantErr:  nil,
		},
		{
			name:     "one reducers",
			key:      "Go",
			reducers: 1,
			want:     0,
			wantErr:  nil,
		},
		{
			name:     "negative number of reducers",
			key:      "Go",
			reducers: -1,
			want:     0,
			wantErr:  ErrInvalidNumReducers,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			num, err := PartitionKey(tt.key, tt.reducers)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"PartitionKey(%q, %d) error = %v, wantErr %v",
					tt.key,
					tt.reducers,
					err,
					tt.wantErr,
				)
			}
			if num != tt.want {
				t.Errorf("PartitionKey(%q, %d) = %d, want %d", tt.key, tt.reducers, num, tt.want)
			}

			if tt.wantErr != nil {
				return
			}
		})
	}
}

func TestPartitionKeyDeterministic(t *testing.T) {
	first, err := PartitionKey("Go", 3)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 100; i++ {
		got, err := PartitionKey("Go", 3)
		if err != nil {
			t.Fatal(err)
		}

		if got != first {
			t.Fatalf("PartitionKey is not deterministic: got %d, want %d", got, first)
		}
	}
}

func TestPartitionIntermediate(t *testing.T) {
	tests := []struct {
		name    string
		pairs   []KeyValue
		num     int
		want    [][]KeyValue
		wantErr error
	}{
		{
			name: "multiple pairs",
			pairs: []KeyValue{
				{key: "Go", value: "1"},
				{key: "Java", value: "1"},
				{key: "Go", value: "1"},
				{key: "Python", value: "1"},
				{key: "Java", value: "1"},
			},
			num: 3,
			want: [][]KeyValue{
				nil,
				{
					{key: "Go", value: "1"},
					{key: "Go", value: "1"},
					{key: "Python", value: "1"},
				},
				{
					{key: "Java", value: "1"},
					{key: "Java", value: "1"},
				},
			},
		},
		{
			name: "duplicate keys",
			pairs: []KeyValue{
				{key: "Go", value: "1"},
				{key: "Go", value: "1"},
				{key: "Go", value: "1"},
			},
			num: 3,
			want: [][]KeyValue{
				nil,
				{
					{key: "Go", value: "1"},
					{key: "Go", value: "1"},
					{key: "Go", value: "1"},
				},
				nil,
			},
		},
		{
			name:  "empty input",
			pairs: []KeyValue{},
			num:   3,
			want:  [][]KeyValue{nil, nil, nil},
		},
		{
			name: "one reducer",
			pairs: []KeyValue{
				{key: "Go", value: "1"},
				{key: "Java", value: "1"},
				{key: "Python", value: "1"},
			},
			num: 1,
			want: [][]KeyValue{
				{
					{key: "Go", value: "1"},
					{key: "Java", value: "1"},
					{key: "Python", value: "1"},
				},
			},
		},
		{
			name:    "zero reducers",
			pairs:   []KeyValue{{key: "Go", value: "1"}},
			num:     0,
			want:    nil,
			wantErr: ErrInvalidNumReducers,
		},
		{
			name:    "negative reducers",
			pairs:   []KeyValue{{key: "Go", value: "1"}},
			num:     -1,
			want:    nil,
			wantErr: ErrInvalidNumReducers,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PartitionIntermediate(tt.pairs, tt.num)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"PartitionIntermediate() error = %v, wantErr %v",
					err,
					tt.wantErr,
				)
			}

			if tt.wantErr != nil {
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"PartitionIntermediate() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}
