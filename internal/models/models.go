package models

type User struct {
	ID       uint
	Username string
	Password string
	Role     string // admin / user
}

type Book struct {
	ID     uint
	Title  string
	Author string
}

type Issue struct {
	ID     uint
	UserID uint
	BookID uint
}