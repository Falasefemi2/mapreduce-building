package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestRunMapReduce(t *testing.T) {
	tests := []struct {
		name        string
		documents   []Document
		numSplits   int
		numReducers int
		mapper      MapFunction
		reducer     ReduceFunction
		want        map[string]string
		wantErr     error
	}{
		{
			name: "multiple documents",
			documents: []Document{
				{Key: "doc1", Value: "Go is awesome"},
				{Key: "doc2", Value: "Go is powerful"},
				{Key: "doc3", Value: "Go is fast"},
			},
			numSplits:   2,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			want: map[string]string{
				"Go":       "3",
				"is":       "3",
				"awesome":  "1",
				"powerful": "1",
				"fast":     "1",
			},
		},
		{
			name: "multiple splits",
			documents: []Document{
				{Key: "doc1", Value: "Go Go"},
				{Key: "doc2", Value: "Java"},
				{Key: "doc3", Value: "Go Java"},
				{Key: "doc4", Value: "Python"},
			},
			numSplits:   2,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			want: map[string]string{
				"Go":     "3",
				"Java":   "2",
				"Python": "1",
			},
		},
		{
			name: "one reducer",
			documents: []Document{
				{Key: "doc1", Value: "Go is fast"},
				{Key: "doc2", Value: "Go is powerful"},
			},
			numSplits:   2,
			numReducers: 1,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			want: map[string]string{
				"Go":       "2",
				"is":       "2",
				"fast":     "1",
				"powerful": "1",
			},
		},
		{
			name:        "empty documents",
			documents:   []Document{},
			numSplits:   2,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			wantErr:     ErrEmptyDocuments,
		},
		{
			name: "zero splits",
			documents: []Document{
				{Key: "doc1", Value: "Go"},
			},
			numSplits:   0,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			wantErr:     ErrInvalidNumSplits,
		},
		{
			name: "negative splits",
			documents: []Document{
				{Key: "doc1", Value: "Go"},
			},
			numSplits:   -1,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			wantErr:     ErrInvalidNumSplits,
		},
		{
			name: "zero reducers",
			documents: []Document{
				{Key: "doc1", Value: "Go"},
			},
			numSplits:   2,
			numReducers: 0,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			wantErr:     ErrInvalidNumReducers,
		},
		{
			name: "negative reducers",
			documents: []Document{
				{Key: "doc1", Value: "Go"},
			},
			numSplits:   2,
			numReducers: -1,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			wantErr:     ErrInvalidNumReducers,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RunMapReduce(
				tt.documents,
				tt.numSplits,
				tt.numReducers,
				tt.mapper,
				tt.reducer,
			)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("RunMapReduce() error = %v, wantErr %v", err, tt.wantErr)
				}
				if got != nil {
					t.Errorf("RunMapReduce() = %v, want nil on error", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("RunMapReduce() unexpected error = %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RunMapReduce() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestRunMapReduceWithFiles(t *testing.T) {
	tests := []struct {
		name        string
		documents   []Document
		numSplits   int
		numReducers int
		mapper      MapFunction
		reducer     ReduceFunction
		want        map[string]string
		wantErr     error
	}{
		{
			name: "multiple documents",
			documents: []Document{
				{Key: "doc1", Value: "Go is awesome"},
				{Key: "doc2", Value: "Go is powerful"},
				{Key: "doc3", Value: "Go is fast"},
			},
			numSplits:   2,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			want: map[string]string{
				"Go":       "3",
				"is":       "3",
				"awesome":  "1",
				"powerful": "1",
				"fast":     "1",
			},
		},
		{
			name: "multiple map tasks",
			documents: []Document{
				{Key: "doc1", Value: "Go Go"},
				{Key: "doc2", Value: "Java"},
				{Key: "doc3", Value: "Go Java"},
				{Key: "doc4", Value: "Python"},
			},
			numSplits:   3,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			want: map[string]string{
				"Go":     "3",
				"Java":   "2",
				"Python": "1",
			},
		},
		{
			name: "one reducer",
			documents: []Document{
				{Key: "doc1", Value: "Go is fast"},
				{Key: "doc2", Value: "Go is powerful"},
			},
			numSplits:   2,
			numReducers: 1,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			want: map[string]string{
				"Go":       "2",
				"is":       "2",
				"fast":     "1",
				"powerful": "1",
			},
		},
		{
			name: "empty document content",
			documents: []Document{
				{Key: "doc1", Value: ""},
				{Key: "doc2", Value: ""},
			},
			numSplits:   2,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			want:        map[string]string{},
		},
		{
			name:        "empty documents",
			documents:   []Document{},
			numSplits:   2,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			wantErr:     ErrEmptyDocuments,
		},
		{
			name: "zero splits",
			documents: []Document{
				{Key: "doc1", Value: "Go"},
			},
			numSplits:   0,
			numReducers: 2,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			wantErr:     ErrInvalidNumSplits,
		},
		{
			name: "zero reducers",
			documents: []Document{
				{Key: "doc1", Value: "Go"},
			},
			numSplits:   1,
			numReducers: 0,
			mapper:      MapFunc,
			reducer:     ReduceFunc,
			wantErr:     ErrInvalidNumReducers,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			got, err := RunMapReduceWithFiles(
				tt.documents,
				tt.numSplits,
				tt.numReducers,
				dir,
				tt.mapper,
				tt.reducer,
			)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}

				if got != nil {
					t.Fatalf("expected nil result on error, got %v", got)
				}

				return
			}

			if err != nil {
				t.Fatalf("RunMapReduceWithFiles() error = %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
