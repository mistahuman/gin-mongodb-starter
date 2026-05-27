package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type ExampleItem struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title       string             `bson:"title"         json:"title"`
	Value       int                `bson:"value"         json:"value"`
	Code        string             `bson:"code"          json:"code"`
	Description *string            `bson:"description,omitempty" json:"description,omitempty"`
}
