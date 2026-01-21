package database

import "github.com/jmoiron/sqlx"

type Stores struct {
	TaskStore *TaskStore
	UserStore *UserStore
}

func NewStores(db *sqlx.DB) *Stores {
	return &Stores{
		TaskStore: NewTaskStore(db),
		UserStore: NewUserStore(db),
	}
}
