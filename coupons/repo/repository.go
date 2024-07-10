package repo

import (
	"coupons/coupons/dto"
	"github.com/google/uuid"
)

type Repository interface {
	Create(coupon dto.CreateCoupon) (uuid.UUID, error)
	Update(coupon dto.UpdateCoupon) error
	GetList(params dto.GetListCoupons) ([]dto.Coupon, error)
	GetListTotal(params dto.GetListCoupons) (uint32, error)
	GetByUuid(uuid uuid.UUID) (dto.Coupon, error)
	GetByPromocode(promo string) (dto.Coupon, error)
	DeleteByUuid(uuid uuid.UUID) error
}
