// Package ent は ent の生成コードを模したもの。型の名前とメソッド名だけを本物に合わせている
package ent

import (
	"context"

	"entgo.io/ent"

	"my-todo/tools/structure/testdata/app/internal/infra/ent/migrate"
)

// 生成器は entgo.io/ent を import している ent パッケージを、ent の生成コードとして扱う
type schemaBase = ent.Schema

type Client struct {
	Todo   *TodoClient
	Schema *migrate.Schema
}

func Open(driver, dsn string) (*Client, error) { return &Client{}, nil }

func IsNotFound(err error) bool { return false }

func (c *Client) Tx(ctx context.Context) (*Tx, error) { return &Tx{}, nil }

func (c *Client) Close() error { return nil }

func (c *Client) Debug() *Client { return c }

type Tx struct {
	Todo *TodoClient
}

func (tx *Tx) Commit() error { return nil }

func (tx *Tx) Rollback() error { return nil }

type Todo struct {
	ID    string
	Title string
}

type TodoClient struct{}

func (c *TodoClient) Create() *TodoCreate { return &TodoCreate{} }

func (c *TodoClient) Query() *TodoQuery { return &TodoQuery{} }

func (c *TodoClient) Get(ctx context.Context, id string) (*Todo, error) { return &Todo{}, nil }

func (c *TodoClient) UpdateOneID(id string) *TodoUpdateOne { return &TodoUpdateOne{} }

func (c *TodoClient) DeleteOneID(id string) *TodoDeleteOne { return &TodoDeleteOne{} }

type TodoCreate struct{}

func (b *TodoCreate) SetID(id string) *TodoCreate { return b }

func (b *TodoCreate) SetTitle(title string) *TodoCreate { return b }

func (b *TodoCreate) Save(ctx context.Context) (*Todo, error) { return &Todo{}, nil }

type TodoQuery struct{}

func (q *TodoQuery) Where(ps ...func()) *TodoQuery { return q }

func (q *TodoQuery) Limit(n int) *TodoQuery { return q }

func (q *TodoQuery) ForUpdate() *TodoQuery { return q }

func (q *TodoQuery) All(ctx context.Context) ([]*Todo, error) { return nil, nil }

func (q *TodoQuery) Only(ctx context.Context) (*Todo, error) { return &Todo{}, nil }

func (q *TodoQuery) Count(ctx context.Context) (int, error) { return 0, nil }

type TodoUpdateOne struct{}

func (b *TodoUpdateOne) SetTitle(title string) *TodoUpdateOne { return b }

func (b *TodoUpdateOne) Save(ctx context.Context) (*Todo, error) { return &Todo{}, nil }

type TodoDeleteOne struct{}

func (b *TodoDeleteOne) Exec(ctx context.Context) error { return nil }
