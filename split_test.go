package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestSplitDocuments(t *testing.T) {
	tests := []struct {
		name      string
		documents []Document
		splits    int
		want      [][]Document
		wantErr   error
	}{
		{
			name: "10 documents 2 splits",
			documents: []Document{
				{key: "doc1", value: "Go"},
				{key: "doc2", value: "Java"},
				{key: "doc3", value: "Python"},
				{key: "doc4", value: "Rust"},
				{key: "doc5", value: "C"},
				{key: "doc6", value: "C++"},
				{key: "doc7", value: "Ruby"},
				{key: "doc8", value: "PHP"},
				{key: "doc9", value: "Kotlin"},
				{key: "doc10", value: "Swift"},
			},
			splits: 2,
			want: [][]Document{
				{
					{key: "doc1", value: "Go"},
					{key: "doc2", value: "Java"},
					{key: "doc3", value: "Python"},
					{key: "doc4", value: "Rust"},
					{key: "doc5", value: "C"},
				},
				{
					{key: "doc6", value: "C++"},
					{key: "doc7", value: "Ruby"},
					{key: "doc8", value: "PHP"},
					{key: "doc9", value: "Kotlin"},
					{key: "doc10", value: "Swift"},
				},
			},
		},
		{
			name: "10 documents 3 splits",
			documents: []Document{
				{key: "doc1", value: "Go"},
				{key: "doc2", value: "Java"},
				{key: "doc3", value: "Python"},
				{key: "doc4", value: "Rust"},
				{key: "doc5", value: "C"},
				{key: "doc6", value: "C++"},
				{key: "doc7", value: "Ruby"},
				{key: "doc8", value: "PHP"},
				{key: "doc9", value: "Kotlin"},
				{key: "doc10", value: "Swift"},
			},
			splits: 3,
			want: [][]Document{
				{
					{key: "doc1", value: "Go"},
					{key: "doc2", value: "Java"},
					{key: "doc3", value: "Python"},
					{key: "doc4", value: "Rust"},
				},
				{
					{key: "doc5", value: "C"},
					{key: "doc6", value: "C++"},
					{key: "doc7", value: "Ruby"},
				},
				{
					{key: "doc8", value: "PHP"},
					{key: "doc9", value: "Kotlin"},
					{key: "doc10", value: "Swift"},
				},
			},
		},
		{
			name: "5 documents 5 splits",
			documents: []Document{
				{key: "doc1", value: "Go"},
				{key: "doc2", value: "Java"},
				{key: "doc3", value: "Python"},
				{key: "doc4", value: "Rust"},
				{key: "doc5", value: "C"},
			},
			splits: 5,
			want: [][]Document{
				{{key: "doc1", value: "Go"}},
				{{key: "doc2", value: "Java"}},
				{{key: "doc3", value: "Python"}},
				{{key: "doc4", value: "Rust"}},
				{{key: "doc5", value: "C"}},
			},
		},
		{
			name: "3 documents 5 requested splits",
			documents: []Document{
				{key: "doc1", value: "Go"},
				{key: "doc2", value: "Java"},
				{key: "doc3", value: "Python"},
			},
			splits: 5,
			want: [][]Document{
				{{key: "doc1", value: "Go"}},
				{{key: "doc2", value: "Java"}},
				{{key: "doc3", value: "Python"}},
			},
		},
		{
			name: "zero splits",
			documents: []Document{
				{key: "doc1", value: "Go"},
			},
			splits:  0,
			wantErr: ErrInvalidNumSplits,
		},
		{
			name: "negative splits",
			documents: []Document{
				{key: "doc1", value: "Go"},
			},
			splits:  -2,
			wantErr: ErrInvalidNumSplits,
		},
		{
			name:      "empty documents",
			documents: []Document{},
			splits:    2,
			wantErr:   ErrInvalidNumSplits,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SplitDocuments(tt.documents, tt.splits)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitDocuments() = %v, want %v", got, tt.want)
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			// Explicitly verify original document order is preserved
			var flattened []Document
			for _, batch := range got {
				flattened = append(flattened, batch...)
			}
			if !reflect.DeepEqual(flattened, tt.documents) {
				t.Errorf("document order not preserved: got %v, want %v", flattened, tt.documents)
			}
		})
	}
}
