package repo

import (
	"coupons/coupons/dto"
	"database/sql"
	"errors"
	"fmt"
	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

const couponsTable = "coupons"

type CouponMariaDb struct {
	db *sql.DB
}

func NewCouponMariaDb(db *sql.DB) *CouponMariaDb {
	return &CouponMariaDb{db}
}

func (repo *CouponMariaDb) Create(coupon dto.CreateCoupon) (uuid.UUID, error) {
	sqlStr, args, err := squirrel.
		Insert(couponsTable).
		Columns("uuid", "title", "description", "promocode").
		Values(uuid.New().String(), coupon.Title, coupon.Description, coupon.Promocode).
		ToSql()

	if err != nil {
		return uuid.UUID{}, fmt.Errorf("repo create coupon sql: %w", err)
	}

	row := repo.db.QueryRow(sqlStr, args...)

	var uuidStr string
	if err := row.Scan(&uuidStr); err != nil {
		return uuid.UUID{}, fmt.Errorf("repo create coupon result scan: %w", err)
	}

	uuidVal, err := uuid.Parse(uuidStr)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("repo create coupon result scan uuid: %w", err)
	}

	return uuidVal, nil
}

func (repo *CouponMariaDb) Update(coupon dto.UpdateCoupon) error {
	if coupon.Title == nil && coupon.Description == nil && coupon.Promocode == nil {
		return errors.New("repo empty coupon update data")
	}

	builder := squirrel.
		Update(couponsTable).
		Where(squirrel.Eq{"uuid": coupon.Uuid.String()})

	if coupon.Title != nil {
		builder = builder.Set("title", *coupon.Title)
	}

	if coupon.Description != nil {
		builder = builder.Set("description", *coupon.Description)
	}

	if coupon.Promocode != nil {
		builder = builder.Set("promocode", *coupon.Promocode)
	}

	sqlStr, args, err := builder.ToSql()

	if err != nil {
		return fmt.Errorf("repo update coupon sql: %w", err)
	}

	res, err := repo.db.Exec(sqlStr, args...)

	if err != nil {
		return fmt.Errorf("repo update coupon sql exec: %w", err)
	}

	rowsCount, err := res.RowsAffected()

	if err != nil {
		return fmt.Errorf("repo update coupon sql exec result: %w", err)
	}

	if rowsCount == 0 {
		return errors.New("repo update coupon no row affected")
	}

	return nil
}

func (repo *CouponMariaDb) GetList(params dto.GetListCoupons) ([]dto.Coupon, error) {
	builder := squirrel.
		Select("uuid", "title", "description", "promocode").
		From(couponsTable).
		Offset(uint64(params.Limit * (params.Page - 1))).
		Limit(uint64(params.Limit))

	builder = repo.setListFilter(builder, params)

	sqlStr, args, err := builder.ToSql()

	if err != nil {
		return nil, fmt.Errorf("repo coupons list sql: %w", err)
	}

	rows, err := repo.db.Query(sqlStr, args...)

	if err != nil {
		return nil, fmt.Errorf("repo coupons list exec result: %w", err)
	}

	defer rows.Close()

	var list []dto.Coupon

	for rows.Next() {
		var item dto.Coupon
		var uuidStr string
		if err := rows.Scan(&uuidStr, &item.Title, &item.Description, &item.Promocode); err != nil {
			return nil, fmt.Errorf("repo coupons list parse result: %w", err)
		}
		item.Uuid, err = uuid.Parse(uuidStr)
		if err != nil {
			return nil, fmt.Errorf("repo coupons list parse result uuid: %w", err)
		}

		list = append(list, item)
	}

	return list, nil
}

func (repo *CouponMariaDb) GetListTotal(params dto.GetListCoupons) (uint32, error) {
	builder := squirrel.
		Select("COUNT(*) AS total").
		From(couponsTable)

	builder = repo.setListFilter(builder, params)

	sqlStr, args, err := builder.ToSql()

	if err != nil {
		return 0, fmt.Errorf("repo coupons list count sql: %w", err)
	}

	row := repo.db.QueryRow(sqlStr, args...)

	var total uint32

	if err := row.Scan(&total); err != nil {
		return 0, fmt.Errorf("repo coupons list count exec: %w", err)
	}

	return total, nil
}

func (repo *CouponMariaDb) GetByUuid(uuidVal uuid.UUID) (dto.Coupon, error) {

	sqlStr, args, err := squirrel.
		Select("uuid", "title", "description", "promocode").
		From(couponsTable).
		Where(squirrel.Eq{"uuid": uuidVal.String()}).
		ToSql()

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("repo get by id coupon sql: %w", err)
	}

	row := repo.db.QueryRow(sqlStr, args...)

	var item dto.Coupon
	var uuidStr string
	if err := row.Scan(&uuidStr, &item.Title, &item.Description, &item.Promocode); err != nil {
		return dto.Coupon{}, fmt.Errorf("repo get by id coupon parse result: %w", err)
	}

	item.Uuid, err = uuid.Parse(uuidStr)
	if err != nil {
		return dto.Coupon{}, fmt.Errorf("repo get by id coupon parse result uuid: %w", err)
	}

	return item, nil
}

func (repo *CouponMariaDb) GetByPromocode(promocode string) (dto.Coupon, error) {
	sqlStr, args, err := squirrel.
		Select("uuid", "title", "description", "promocode").
		From(couponsTable).
		Where(squirrel.Eq{"promocode": promocode}).
		ToSql()

	if err != nil {
		return dto.Coupon{}, fmt.Errorf("repo get by promocode coupon sql: %w", err)
	}

	row := repo.db.QueryRow(sqlStr, args...)

	var item dto.Coupon
	var uuidStr string
	if err := row.Scan(&uuidStr, &item.Title, &item.Description, &item.Promocode); err != nil {
		return dto.Coupon{}, fmt.Errorf("repo get by promocode coupon parse result: %w", err)
	}

	item.Uuid, err = uuid.Parse(uuidStr)
	if err != nil {
		return dto.Coupon{}, fmt.Errorf("repo get by promocode coupon parse result uuid: %w", err)
	}

	return item, nil
}

func (repo *CouponMariaDb) DeleteByUuid(uuidVal uuid.UUID) error {
	sqlStr, args, err := squirrel.
		Delete(couponsTable).
		Where(squirrel.Eq{"uuid": uuidVal.String()}).
		ToSql()

	if err != nil {
		return fmt.Errorf("repo delete coupon sql: %w", err)
	}

	res, err := repo.db.Exec(sqlStr, args...)

	if err != nil {
		return fmt.Errorf("repo delete coupon sql exec: %w", err)
	}

	rowsCount, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo delete coupon sql exec result: %w", err)
	}

	if rowsCount == 0 {
		return errors.New("repo delete coupon no row affected")
	}

	return nil
}

func (repo *CouponMariaDb) setListFilter(builder squirrel.SelectBuilder, params dto.GetListCoupons) squirrel.SelectBuilder {
	if params.Title != "" {
		builder.Where("title LIKE ?", fmt.Sprint("%", params.Title, "%"))
	}

	return builder
}
