package dto

import (
	"github.com/google/uuid"
)

type CreateCoupon struct {
	Title       string
	Description string
	Promocode   string
}

type UpdateCoupon struct {
	Uuid        uuid.UUID
	Title       *string
	Description *string
	Promocode   *string
}

type GetListCoupons struct {
	Page  uint32
	Limit uint32
	Uuid  uuid.UUID
	Title string
}
