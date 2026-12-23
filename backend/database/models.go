package database

// При добавлении полей добавить их в параметры в структурах {type}Params в db_{type}_operations.go
import "time"

type User struct {
	ID           int64  `database:"id" json:"id"`
	Username     string `database:"username" json:"username"`
	PasswordHash string `database:"password_hash" json:"-"`
}

type Child struct {
	ID       int64  `database:"id" json:"id"`
	Name     string `database:"name" json:"name"`
	UserID   int64  `database:"user_id" json:"user_id"`
	FamilyID int64  `database:"family_id" json:"family_id"`
}

type Event struct {
	ID      int64     `database:"id" json:"id"`
	Name    string    `database:"name" json:"name"`
	StartAt time.Time `database:"start_at" json:"start_at"`
	EndAt   time.Time `database:"end_at" json:"end_at"`
	Repeat  int64     `database:"repeat" json:"repeat"` // 0 - no repeat, 1 - every year, 2 - every month, 3 - every week, 4 - every day, TODO: можно мигрировать на int8
	ChildID int64     `database:"child_id" json:"child_id"`
}

type Family struct {
	ID      int64  `database:"id" json:"id"`
	Name    string `database:"name" json:"name"`
	AdminID int64  `database:"admin_id" json:"admin_id"`
}
