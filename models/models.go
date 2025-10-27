package models

import (
	"context"
	"time"

	"github.com/omniful/go_commons/db/nosql/mongodm/doc"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Order struct {
	doc.Doc   
	ID        bson.ObjectID `json:"_id" bson:"_id,omitempty"`
	OrderId   string             `json:"orderid" bson:"orderid"`
	SellerId  string             `json:"sellerid" bson:"sellerid"`
	Items     []OrderItem        `json:"items" bson:"items"`
	Status    string             `json:"status" bson:"status"`
	CreatedAt time.Time          `json:"createdat" bson:"createdat"`
	UpdatedAt time.Time          `json:"updatedat" bson:"updatedat"`
}

func (u *Order) Initialise(ctx context.Context)     { /* initialization logic */ }
func (u *Order) Validate(ctx context.Context) error { /* validation logic */ return nil}
func (u *Order) GetID() bson.ObjectID               { return u.ID }
func (u *Order) SetID(id bson.ObjectID)             { u.ID = id }
func (u *Order) SetCreatedAt(t time.Time)           { u.CreatedAt = t }
func (u *Order) SetUpdatedAt(t time.Time)           { u.UpdatedAt = t }

// Scoping methods
func (u *Order) IsTenantScoped() bool { return false }
func (u *Order) IsSellerScoped() bool { return false }
func (u *Order) IsHubScoped() bool    { return false }
type OrderItem struct {
	ID     primitive.ObjectID `json:"_id" bson:"_id,omitempty"`
	ItemId string             `json:"itemid" bson:"itemid"`
	Qty    string             `json:"qty" bson:"qty"`
}

type Orderx struct {
	SNo      string `json:"sno"`
	SellerID string `json:"seller_id"`
	OrderID  string `json:"order_id"`
	ItemID   string `json:"item_id"`
	Quantity string `json:"quantity"`
	Status   string `json:"status"`
}

type OrderResponse struct {
	ValidOrders   []Orderx `json:"valid_orders"`
	MissingOrders []Orderx `json:"missing_orders"`
}

type Response struct{
	Message string `json:"message"`
	// Status string `json:"status"`
}
type Req struct{
	OrderId string `json:"order_id"`
	ItemId string `json:"item_id"`
	Quantity string `json:"quantity"`
}