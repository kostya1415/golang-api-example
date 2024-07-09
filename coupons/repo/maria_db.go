package repo

import (
	"coupons/coupons/coupons_gen"
	"coupons/coupons/dto"
	"database/sql"
)

type MariaDb struct {
	db *sql.DB
}

func NewMariaDb(db *sql.DB) *MariaDb {
	return &MariaDb{db}
}

func (repo *MariaDb) Create(coupon dto.CreateCoupon) (*coupons_gen.CouponResponse, error) {
	return nil, nil // todo
}

func (repo *MariaDb) Update(coupon dto.UpdateCoupon) (*coupons_gen.CouponResponse, error) {
	return nil, nil // todo
}

func (repo *MariaDb) GetList(params dto.GetListCoupons) (*coupons_gen.CouponsListResponse, error) {
	return nil, nil // todo
}

func (repo *MariaDb) GetByUuid(uuid string) (*coupons_gen.CouponResponse, error) {
	return nil, nil // todo
}

func (repo *MariaDb) GetByPromocode(uuid string) (*coupons_gen.CouponResponse, error) {
	return nil, nil // todo
}

func (repo *MariaDb) DeleteByUuid(uuid string) (*coupons_gen.DeletedResponse, error) {
	return nil, nil // todo
}
