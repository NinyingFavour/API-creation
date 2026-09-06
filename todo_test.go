package todo_test

import (
	"context"
	"my-fist-api/internal/db"
	"my-fist-api/internal/todo"
	"reflect"
	"testing"
)

type MockDB struct {
	items []db.Item
}

func (m *MockDB) InsertItem(_ context.Context, item db.Item) error {
	m.items = append(m.items, item)
	return nil
}

func (m *MockDB) GetAllItems(_ context.Context) ([]db.Item, error) {
	return m.items, nil
}

func TestService_Search(t *testing.T) {

	tests := []struct {
		name           string
		toDosToAdd     []string
		query          string
		expectecResult []string
	}{
		{
			name:           "given a todo of shop and a search of sh,i should get shop back",
			toDosToAdd:     []string{"shop"},
			query:          "sh",
			expectecResult: []string{"shop"},
		},
		{
			name:           "still return shop, even if the case doesn't match",
			toDosToAdd:     []string{"Shopping"},
			query:          "sh",
			expectecResult: []string{"Shopping"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &MockDB{}
			svc := todo.NewService(m)
			for _, toAdd := range tt.toDosToAdd {
				err := svc.Add(toAdd)
				if err != nil {
					t.Error(err)
				}
			}
			got, err := svc.Search(tt.query)
			if err != nil {
				t.Error(err)
			}
			if !reflect.DeepEqual(got, tt.expectecResult) {
				t.Errorf("Search() = %v, want %v", got, tt.expectecResult)
			}
		})
	}
}
