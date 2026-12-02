package data

import (
	"context"

	"github.com/flightzw/golego/aip"
	"github.com/flightzw/kratos-layout/internal/biz"
)

type todoRepo struct {
	data *Data
}

func NewTodoRepo(data *Data) biz.TodoRepo {
	return &todoRepo{data: data}
}

// CreateTodo implements [biz.TodoRepo].
func (t *todoRepo) CreateTodo(ctx context.Context, data *biz.Todo) (int32, error) {
	panic("unimplemented")
}

// DeleteTodo implements [biz.TodoRepo].
func (t *todoRepo) DeleteTodo(ctx context.Context, id int32) error {
	panic("unimplemented")
}

// GetTodo implements [biz.TodoRepo].
func (t *todoRepo) GetTodo(ctx context.Context, id int32) (*biz.Todo, error) {
	panic("unimplemented")
}

// ListTodo implements [biz.TodoRepo].
func (t *todoRepo) ListTodo(ctx context.Context, opts ...aip.ListOption) ([]*biz.Todo, int64, error) {
	panic("unimplemented")
}

// UpdateTodo implements [biz.TodoRepo].
func (t *todoRepo) UpdateTodo(ctx context.Context, id int32, form *biz.UpdateTodoForm) error {
	panic("unimplemented")
}
