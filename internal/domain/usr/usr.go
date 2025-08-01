package usr

import (
	"log"
	"time"

	events "github.com/williamkoller/stix/internal/domain/events/usr"
	"github.com/williamkoller/stix/internal/domain/shared"
)

type User struct {
	ID        string
	Name      string
	Nickname  string
	Age       int
	Email     string
	Pass      string
	Active    bool
	CreatedAt time.Time
	Events    []interface{}
}

func NewUser(u *User) *User {
	if err := ValidateEmail(u.Email); err != nil {
		log.Panic(err)
	}
	if err := ValidatePassword(u.Pass); err != nil {
		log.Panic(err)
	}

	usr := &User{
		ID:        shared.GenerateUUID(),
		Name:      u.Name,
		Nickname:  shared.GenerateSlug(u.Name),
		Age:       u.Age,
		Email:     u.Email,
		Pass:      u.Pass,
		Active:    true,
		CreatedAt: time.Now(),
	}
	usr.AddEvent(events.UserCreatedEvent{ID: usr.ID, Email: usr.Email})
	return usr
}

func (u *User) AddEvent(e interface{}) {
	u.Events = append(u.Events, e)
}
