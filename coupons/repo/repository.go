package repo

import (
	"coupons/coupons/coupons_gen"
	"coupons/coupons/dto"
)

type Repository interface {
	Create(coupon dto.CreateCoupon) (*coupons_gen.CouponResponse, error)
	Update(coupon dto.UpdateCoupon) (*coupons_gen.CouponResponse, error)
	GetList(params dto.GetListCoupons) (*coupons_gen.CouponsListResponse, error)
	GetByUuid(uuid string) (*coupons_gen.CouponResponse, error)
	GetByPromocode(promo string) (*coupons_gen.CouponResponse, error)
	DeleteByUuid(uuid string) (*coupons_gen.DeletedResponse, error)
}
