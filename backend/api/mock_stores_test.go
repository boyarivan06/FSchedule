package api

import (
	"context"

	"FSchedule/api/mock"
	"FSchedule/database"
)

type mockUserStore struct{ mock.Mock }

func (m *mockUserStore) GetManyByParams(ctx context.Context, p database.UserParams) ([]database.User, error) {
	args := m.Called(ctx, p)
	users, _ := args.Get(0).([]database.User)
	return users, args.Error(1)
}

func (m *mockUserStore) GetById(ctx context.Context, id int) (database.User, error) {
	args := m.Called(ctx, id)
	user, _ := args.Get(0).(database.User)
	return user, args.Error(1)
}

func (m *mockUserStore) GetByUsername(ctx context.Context, username string) (database.User, error) {
	args := m.Called(ctx, username)
	user, _ := args.Get(0).(database.User)
	return user, args.Error(1)
}

func (m *mockUserStore) Create(ctx context.Context, u database.User) (database.User, error) {
	args := m.Called(ctx, u)
	user, _ := args.Get(0).(database.User)
	return user, args.Error(1)
}

func (m *mockUserStore) Update(ctx context.Context, id int64, p database.UserParams) error {
	args := m.Called(ctx, id, p)
	return args.Error(0)
}

func (m *mockUserStore) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type mockChildStore struct{ mock.Mock }

func (m *mockChildStore) GetManyByParams(ctx context.Context, p database.ChildParams) ([]database.Child, error) {
	args := m.Called(ctx, p)
	children, _ := args.Get(0).([]database.Child)
	return children, args.Error(1)
}

func (m *mockChildStore) GetById(ctx context.Context, id int) (database.Child, error) {
	args := m.Called(ctx, id)
	child, _ := args.Get(0).(database.Child)
	return child, args.Error(1)
}

func (m *mockChildStore) Create(ctx context.Context, c database.Child) (database.Child, error) {
	args := m.Called(ctx, c)
	child, _ := args.Get(0).(database.Child)
	return child, args.Error(1)
}

func (m *mockChildStore) Update(ctx context.Context, id int64, p database.ChildParams) error {
	args := m.Called(ctx, id, p)
	return args.Error(0)
}

func (m *mockChildStore) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type mockEventStore struct{ mock.Mock }

func (m *mockEventStore) GetManyByParams(ctx context.Context, p database.EventParams) ([]database.Event, error) {
	args := m.Called(ctx, p)
	events, _ := args.Get(0).([]database.Event)
	return events, args.Error(1)
}

func (m *mockEventStore) GetById(ctx context.Context, id int) (database.Event, error) {
	args := m.Called(ctx, id)
	event, _ := args.Get(0).(database.Event)
	return event, args.Error(1)
}

func (m *mockEventStore) Create(ctx context.Context, e database.Event) (database.Event, error) {
	args := m.Called(ctx, e)
	event, _ := args.Get(0).(database.Event)
	return event, args.Error(1)
}

func (m *mockEventStore) Update(ctx context.Context, id int64, p database.EventParams) error {
	args := m.Called(ctx, id, p)
	return args.Error(0)
}

func (m *mockEventStore) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type mockFamilyStore struct{ mock.Mock }

func (m *mockFamilyStore) GetManyByParams(ctx context.Context, p database.FamilyParams) ([]database.Family, error) {
	args := m.Called(ctx, p)
	families, _ := args.Get(0).([]database.Family)
	return families, args.Error(1)
}

func (m *mockFamilyStore) GetById(ctx context.Context, id int) (database.Family, error) {
	args := m.Called(ctx, id)
	family, _ := args.Get(0).(database.Family)
	return family, args.Error(1)
}

func (m *mockFamilyStore) Create(ctx context.Context, f database.Family) (database.Family, error) {
	args := m.Called(ctx, f)
	family, _ := args.Get(0).(database.Family)
	return family, args.Error(1)
}

func (m *mockFamilyStore) Update(ctx context.Context, id int64, p database.FamilyParams) error {
	args := m.Called(ctx, id, p)
	return args.Error(0)
}

func (m *mockFamilyStore) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

var (
	_ userStore   = (*mockUserStore)(nil)
	_ childStore  = (*mockChildStore)(nil)
	_ eventStore  = (*mockEventStore)(nil)
	_ familyStore = (*mockFamilyStore)(nil)
)
