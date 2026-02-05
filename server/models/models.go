package models

import "go.mongodb.org/mongo-driver/v2/bson"

type Student struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserId    string        `bson:"user_id" json:"user_id"`
	FirstName string        `bson:"first_name" json:"first_name" validate:"required"`
	LastName  string        `bson:"last_name" json:"last_name" validate:"required"`
	RegNumber string        `bson:"reg_number" json:"reg_number" validate:"required,min=11,max=11"`
	Role      string        `bson:"role" json:"role" validate:"required,oneof=student admin"`
	Password  string        `bson:"password" json:"password" validate:"required,min=6"`
	Token     string        `bson:"token,omitempty" json:"token,omitempty"`
	Results   []Results     `bson:"results,omitempty" json:"results,omitempty"`
}

type Results struct {
	Session  Session   `bson:"session" json:"session" validate:"required,dive"`
	Semester string    `bson:"semester" json:"semester" validate:"required,oneof=first second"`
	Courses  []Courses `bson:"courses" json:"courses" validate:"required,dive"`
}

type Courses struct {
	Title    string  `bson:"title" json:"title" validate:"required"`
	Department string  `bson:"department" json:"department" validate:"required,min=3,max=3"`
	Code     int     `bson:"code" json:"code" validate:"required"`
	UnitLoad int     `bson:"unit_load" json:"unit_load" validate:"required,min=1,max=6"`
	Score    float64 `bson:"score" json:"score" validate:"required,min=0,max=100"`
	Grade    string  `bson:"grade" json:"grade" validate:"required,oneof=A B C F"`
	Point    int `bson:"point" json:"point" validate:"required,min=0,max=5"`
}

type Session struct {
	Year  string `bson:"year" json:"year" validate:"required"`
	Level int    `bson:"level" json:"level" validate:"required,oneof=200 300 400 500"`
}