package api

import (
	"context"

	"FSchedule/database"
)

// Интерфейсы описаны в api-пакете, чтобы обработчики зависели от контракта,
// а не от конкретного pgx-репозитория. В тестах вместо них подставляются моки.

type userStore interface {
	GetByUsername(ctx context.Context, username string) (database.User, error)
	Create(ctx context.Context, u database.User) (database.User, error)
}

type childStore interface {
	GetManyByParams(ctx context.Context, p database.ChildParams) ([]database.Child, error)
	GetById(ctx context.Context, id int) (database.Child, error)
	Create(ctx context.Context, c database.Child) (database.Child, error)
	Update(ctx context.Context, id int64, p database.ChildParams) error
	Delete(ctx context.Context, id int64) error
}

type eventStore interface {
	GetManyByParams(ctx context.Context, p database.EventParams) ([]database.Event, error)
	GetById(ctx context.Context, id int) (database.Event, error)
	Create(ctx context.Context, e database.Event) (database.Event, error)
	Update(ctx context.Context, id int64, p database.EventParams) error
	Delete(ctx context.Context, id int64) error
}

type familyStore interface {
	GetByAdminID(ctx context.Context, adminID int64) (database.Family, error)
	Create(ctx context.Context, f database.Family) (database.Family, error)
	Update(ctx context.Context, id int64, p database.FamilyParams) error
	Delete(ctx context.Context, id int64) error
}

type dataStore struct {
	Users    userStore
	Children childStore
	Events   eventStore
	Families familyStore
}
