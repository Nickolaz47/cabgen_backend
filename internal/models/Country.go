package models

type Country struct {
	ID    uint
	Code  string
	Names JSONMap
	Users []User
}
