package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Settings struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	SiteName    string             `json:"siteName" bson:"siteName"`
	SiteEmail   string             `json:"siteEmail" bson:"siteEmail"`
	SitePhone   string             `json:"sitePhone" bson:"sitePhone"`
	Logo        string             `json:"logo" bson:"logo"`
	Currency    string             `json:"currency" bson:"currency"`
	TaxRate     float64            `json:"taxRate" bson:"taxRate"`
	ShippingFee float64            `json:"shippingFee" bson:"shippingFee"`
}