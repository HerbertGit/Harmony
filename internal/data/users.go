package data

import (
	"github.com/google/uuid"
)

type Storage struct {
	users []User
}

func CreateUsersStorage() Storage {
	return Storage{
		users: make([]User, 0),
	}
}

func (s *Storage) Add(name, role string) string {
	id := uuid.New().String()
	s.users = append(s.users, User{Id: id, Username: name, Role: role})
	return id
}

func (s *Storage) Get(id string) *User {
	for i := range len(s.users) {
		if s.users[i].Id == id {
			return &s.users[i]
		}
	}
	return nil
}

func (s *Storage) List() []User {
	return s.users
}

func (s *Storage) GetByIds(id []string) []User {
	found := make([]User, 0)

	for i := range len(s.users) {
		if hasId(id, s.users[i].Id) {
			found = append(found, s.users[i])
		}
	}
	return found
}

func hasId(list []string, id string) bool {
	for i := range len(list) {
		if list[i] == id {
			return true
		}
	}
	return false
}
