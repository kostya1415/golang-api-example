package usercase

import (
	"coupons/coupons/coupons_gen"
	"coupons/coupons/dto"
	"coupons/coupons/errs"
	"coupons/coupons/repo"
	"fmt"
)

type CouponsUserCase struct {
	r repo.Repository
}

func NewCouponsUserCase(r repo.Repository) *CouponsUserCase {
	return &CouponsUserCase{r}
}

func (uc *CouponsUserCase) Create(couponReq dto.CreateCoupon) (*coupons_gen.CouponResponse, error) {

	couponDup, err := uc.r.GetByPromocode(couponReq.Promocode)

	if err != nil {
		return nil, fmt.Errorf("coupon create conflict check: %w", err)
	}

	if couponDup != nil {
		return nil, errs.NewErrorAlreadyExists("A coupon with this promocode already exists")
	}

	couponResp, err := uc.r.Create(couponReq)

	if err != nil {
		return nil, fmt.Errorf("coupon create: %w", err)
	}

	return couponResp, nil
}

func (uc *CouponsUserCase) Update(couponReq dto.UpdateCoupon) (*coupons_gen.CouponResponse, error) {

	if couponReq.Promocode != nil {
		couponDup, err := uc.r.GetByPromocode(*couponReq.Promocode)

		if err != nil {
			return nil, fmt.Errorf("coupon update conflict check: %w", err)
		}

		if couponDup != nil {
			if couponDup.Id != couponReq.Uuid.String() {
				return nil, errs.NewErrorAlreadyExists("A coupon with this promocode already exists")
			}
		}
	}

	couponResp, err := uc.r.Update(couponReq)

	if err != nil {
		return nil, fmt.Errorf("coupon update: %w", err)
	}

	return couponResp, nil
}

func (uc *CouponsUserCase) GetList(params *dto.GetListCoupons) (*coupons_gen.CouponsListResponse, error) {
	return nil, nil //todo
}

func (uc *CouponsUserCase) GetById(uuid string) (*coupons_gen.CouponResponse, error) {
	return nil, nil //todo
}

func (uc *CouponsUserCase) Delete(uuid string) (*coupons_gen.DeletedResponse, error) {
	return nil, nil //todo
}
