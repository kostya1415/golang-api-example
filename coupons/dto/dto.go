package dto

import (
	"github.com/google/uuid"
)

type Coupon struct {
	Uuid        uuid.UUID
	Title       string
	Description string
	Promocode   string
}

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
	Title string
}

type PaginationCoupons struct {
	Page  uint32
	Limit uint32
	Pages uint32
	Total uint32
	List  []Coupon
}
