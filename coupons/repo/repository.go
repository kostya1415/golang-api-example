package repo

import (
	"context"
	"coupons/coupons/dto"
	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, coupon dto.CreateCoupon) (uuid.UUID, error)
	Update(ctx context.Context, coupon dto.UpdateCoupon) error
	GetList(ctx context.Context, params dto.GetListCoupons) ([]dto.Coupon, error)
	GetListTotal(ctx context.Context, params dto.GetListCoupons) (uint32, error)
	GetByUuid(ctx context.Context, uuid uuid.UUID) (dto.Coupon, error)
	GetByPromocode(ctx context.Context, promo string) (dto.Coupon, error)
	DeleteByUuid(ctx context.Context, uuid uuid.UUID) error
}
