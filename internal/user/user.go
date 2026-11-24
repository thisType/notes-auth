package user

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email     string        `bson:"email" json:"email"`
	PassWordH string        `bson:"passwordH" json:"json"`
	Role      string        `bson:"role" json:"role"`
	CreatedOn time.Time     `bson:"createdOn" json:"createdOn"`
	UpdatedOn time.Time     `bson:"updateOn" json:"updatedOn"`
}

type PublicUser struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedOn time.Time `json:"createdOn"`
	UpdateOn  time.Time `json:"updatedOn"`
}

func ToPublicUser(u User) PublicUser {
	return PublicUser{
		ID:        u.ID.Hex(),
		Email:     u.Email,
		Role:      u.Role,
		CreatedOn: u.CreatedOn,
		UpdateOn:  u.UpdatedOn,
	}
}
