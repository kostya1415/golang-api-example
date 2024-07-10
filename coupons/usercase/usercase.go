package usercase

import (
	"coupons/coupons/dto"
	"coupons/coupons/errs"
	"coupons/coupons/repo"
	"fmt"
	"github.com/google/uuid"
	"math"
)

type CouponUserCase struct {
	r repo.Repository
}

func NewCouponUserCase(r repo.Repository) *CouponUserCase {
	return &CouponUserCase{r}
}

func (uc *CouponUserCase) Create(couponReq dto.CreateCoupon) (dto.Coupon, error) {

	couponDup, err := uc.r.GetByPromocode(couponReq.Promocode)

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon create conflict check: %w", err)
	}

	if couponDup.Uuid.String() != "" {
		return dto.Coupon{}, errs.NewErrorAlreadyExists("coupon with this promocode already exists")
	}

	uuidVal, err := uc.r.Create(couponReq)

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon create: %w", err)
	}

	couponResp, err := uc.r.GetByUuid(uuidVal)

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon create existence check: %w", err)
	}

	return couponResp, nil
}

func (uc *CouponUserCase) Update(couponReq dto.UpdateCoupon) (dto.Coupon, error) {

	if couponReq.Promocode != nil {
		couponDup, err := uc.r.GetByPromocode(*couponReq.Promocode)

		if err != nil {
			return dto.Coupon{}, fmt.Errorf("uc coupon update conflict check: %w", err)
		}

		if couponDup.Uuid.String() != "" && couponDup.Uuid.String() != couponReq.Uuid.String() {
			return dto.Coupon{}, errs.NewErrorAlreadyExists("coupon with this promocode already exists")
		}
	}

	if err := uc.r.Update(couponReq); err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon update: %w", err)
	}

	couponResp, err := uc.r.GetByUuid(couponReq.Uuid)

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon update existence check: %w", err)
	}

	return couponResp, nil
}

func (uc *CouponUserCase) GetList(params dto.GetListCoupons) (dto.PaginationCoupons, error) {

	couponsResp, err := uc.r.GetList(params)

	if err != nil {
		return dto.PaginationCoupons{}, fmt.Errorf("uc coupon list: %w", err)
	}

	totalResp, err := uc.r.GetListTotal(params)

	if err != nil {
		return dto.PaginationCoupons{}, fmt.Errorf("uc coupon list count: %w", err)
	}

	pgn := dto.PaginationCoupons{
		Page:  params.Page,
		Limit: params.Limit,
		Pages: uint32(math.Ceil(float64(totalResp) / float64(params.Limit))),
		Total: totalResp,
		List:  couponsResp,
	}

	return pgn, nil
}

func (uc *CouponUserCase) GetById(uuid uuid.UUID) (dto.Coupon, error) {

	couponResp, err := uc.r.GetByUuid(uuid)

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("uc coupon get by id: %w", err)
	}

	if couponResp.Uuid.String() == "" {
		return dto.Coupon{}, errs.NewErrorNotFound("coupon not found")
	}

	return couponResp, nil
}

func (uc *CouponUserCase) Delete(uuid uuid.UUID) error {
	if err := uc.r.DeleteByUuid(uuid); err != nil {
		return fmt.Errorf("uc coupon delete: %w", err)
	}

	return nil
}
