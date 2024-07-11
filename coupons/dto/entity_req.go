package dto

import (
	"github.com/google/uuid"
)

type CreateCoupon struct {
	Title       string
	Description string
	Promocode   string
}

type EditCoupon struct {
	Uuid        uuid.UUID
	Title       *string
	Description *string
	Promocode   *string
}

type GetCoupons struct {
	Page  uint32
	Limit uint32
	Title string
}
