package ion_test

import (
	"testing"

	. "github.com/sokool/ion"
)

func TestReadersReadQuery(t *testing.T) {
	ctx := t.Context()
	query := filter{2}

	got, err := Readers.Use(NewUsers).Read[user](ctx, query)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("Read returned %d users, want 2", len(got))
	}
	if got[0].name != "Ada Lovelace" || got[1].name != "Grace Hopper" {
		t.Fatalf("Read returned unexpected users: %#v", got)
	}
}

type user struct {
	id    string
	name  string
	email string
}

type filter struct {
	count int
}

func NewUsers(q filter) Reader[user] {
	u := &users{
		values: []user{
			{id: "1", name: "Ada Lovelace", email: "ada@example.com"},
			{id: "2", name: "Grace Hopper", email: "grace@example.com"},
			{id: "3", name: "Katherine Johnson", email: "katherine@example.com"},
		},
	}
	if q.count < len(u.values) {
		u.values = u.values[:q.count]
	}
	return u
}

type users struct {
	values []user
}

func (u *users) Read(_ Context) ([]user, error) {
	return u.values, nil
}
