package usercase

import (
	"context"
	"coupons/coupons/dto"
	"coupons/coupons/errs"
	"coupons/coupons/repository"
	"fmt"
	"github.com/google/uuid"
	"math"
)

type CouponUserCase struct {
	r repository.Repository
}

func NewCouponUserCase(r repository.Repository) CouponUserCase {
	return CouponUserCase{r}
}

func (uc *CouponUserCase) Create(ctx context.Context, couponReq dto.CreateCoupon) (dto.Coupon, error) {

	_, err := uc.r.GetByPromocode(ctx, couponReq.Promocode)

	if err == nil {
		return dto.Coupon{}, errs.NewErrorAlreadyExists("coupon with this promocode already exists")
	} else {
		if !errs.IsErrorNotFound(err) {
			return dto.Coupon{}, fmt.Errorf("uc coupon create conflict check: %w", err)
		}
	}

	uuidVal, err := uc.r.Create(ctx, couponReq)

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon create: %w", err)
	}

	couponResp, err := uc.r.GetByUuid(ctx, uuidVal)

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon create existence check: %w", err)
	}

	return couponResp, nil
}

func (uc *CouponUserCase) Update(ctx context.Context, couponReq dto.EditCoupon) (dto.Coupon, error) {

	if couponReq.Promocode != nil {
		couponDup, err := uc.r.GetByPromocode(ctx, *couponReq.Promocode)

		if err == nil {
			if couponReq.Uuid.String() != couponDup.Uuid.String() {
				return dto.Coupon{}, errs.NewErrorAlreadyExists("coupon with this promocode already exists")
			}
		} else {
			if !errs.IsErrorNotFound(err) {
				return dto.Coupon{}, fmt.Errorf("uc coupon update conflict check: %w", err)
			}
		}
	}

	if err := uc.r.Update(ctx, couponReq); err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon update: %w", err)
	}

	couponResp, err := uc.r.GetByUuid(ctx, couponReq.Uuid)

	if err != nil {
		if errs.IsErrorNotFound(err) {
			return dto.Coupon{}, err
		}
		return dto.Coupon{}, fmt.Errorf("uc coupon update existence check: %w", err)
	}

	return couponResp, nil
}

func (uc *CouponUserCase) GetList(ctx context.Context, params dto.GetCoupons) (dto.CouponListPagination, error) {

	couponsResp, err := uc.r.GetList(ctx, params)

	if err != nil {
		return dto.CouponListPagination{}, fmt.Errorf("uc coupon list: %w", err)
	}

	totalResp, err := uc.r.GetListTotal(ctx, params)

	if err != nil {
		return dto.CouponListPagination{}, fmt.Errorf("uc coupon list count: %w", err)
	}

	pgn := dto.CouponListPagination{
		Page:  params.Page,
		Limit: params.Limit,
		Pages: uint32(math.Ceil(float64(totalResp) / float64(params.Limit))),
		Total: totalResp,
		List:  couponsResp,
	}

	return pgn, nil
}

func (uc *CouponUserCase) GetByUuid(ctx context.Context, uuid uuid.UUID) (dto.Coupon, error) {

	couponResp, err := uc.r.GetByUuid(ctx, uuid)

	if err != nil {
		if errs.IsErrorNotFound(err) {
			return dto.Coupon{}, err
		}
		return dto.Coupon{}, fmt.Errorf("uc coupon get by id: %w", err)
	}

	return couponResp, nil
}

func (uc *CouponUserCase) Delete(ctx context.Context, uuid uuid.UUID) error {
	if err := uc.r.DeleteByUuid(ctx, uuid); err != nil {
		if errs.IsErrorNotFound(err) {
			return err
		}
		return fmt.Errorf("uc coupon delete: %w", err)
	}

	return nil
}
