package repository

import (
	"context"
	"coupons/coupons/dto"
	"coupons/coupons/errs"
	"database/sql"
	"errors"
	"fmt"
	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

const couponsTable = "coupons"

type CouponMariaDb struct {
	log *zerolog.Logger
	db  *sql.DB
}

func NewCouponMariaDb(db *sql.DB, logSrv *zerolog.Logger) *CouponMariaDb {
	return &CouponMariaDb{log: logSrv, db: db}
}

func (repo *CouponMariaDb) Create(ctx context.Context, coupon dto.CreateCoupon) (uuid.UUID, error) {
	sqlStr, args, err := squirrel.
		Insert(couponsTable).
		Columns("uuid", "title", "description", "promocode").
		Values(uuid.New().String(), coupon.Title, coupon.Description, coupon.Promocode).
		Suffix("RETURNING uuid").
		ToSql()

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Any("coupon", coupon).Msg("repository create coupon sql")
		return uuid.UUID{}, errs.NewErrorBadQuery()
	}

	row := repo.db.QueryRow(sqlStr, args...)

	var uuidStr string
	if err := row.Scan(&uuidStr); err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository create coupon result scan")
		return uuid.UUID{}, errs.NewErrorBadQuery()
	}

	uuidVal, err := uuid.Parse(uuidStr)
	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("uuid", uuidStr).Msg("repository create coupon result scan uuid")
		return uuid.UUID{}, errs.NewErrorBadQuery()
	}

	return uuidVal, nil
}

func (repo *CouponMariaDb) Update(ctx context.Context, coupon dto.EditCoupon) error {
	if coupon.Title == nil && coupon.Description == nil && coupon.Promocode == nil {
		repo.log.Error().Ctx(ctx).Msg("repository empty coupon update data")
		return errs.NewErrorBadQuery()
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
		repo.log.Error().Ctx(ctx).Err(err).Any("coupon", coupon).Msg("repository update coupon sql")
		return errs.NewErrorBadQuery()
	}

	res, err := repo.db.Exec(sqlStr, args...)

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository update coupon sql exec")
		return errs.NewErrorBadQuery()
	}

	rowsCount, err := res.RowsAffected()

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository update coupon sql exec result")
		return errs.NewErrorBadQuery()
	}

	if rowsCount == 0 {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository update coupon no row affected")
		return errs.NewErrorBadQuery()
	}

	return nil
}

func (repo *CouponMariaDb) GetList(ctx context.Context, params dto.GetCoupons) ([]dto.Coupon, error) {
	builder := squirrel.
		Select("uuid", "title", "description", "promocode").
		From(couponsTable).
		Offset(uint64(params.Limit * (params.Page - 1))).
		Limit(uint64(params.Limit))

	builder = repo.setListFilter(builder, params)

	sqlStr, args, err := builder.ToSql()

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Any("params", params).Msg("repository coupons list sql")
		return nil, errs.NewErrorBadQuery()
	}

	rows, err := repo.db.Query(sqlStr, args...)

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository coupons list exec result")
		return nil, errs.NewErrorBadQuery()
	}

	defer rows.Close()

	var list []dto.Coupon

	for rows.Next() {
		var item dto.Coupon
		var uuidStr string
		var descriptionSql sql.NullString
		if err := rows.Scan(&uuidStr, &item.Title, &descriptionSql, &item.Promocode); err != nil {
			repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository coupons list parse result")
			return nil, errs.NewErrorBadQuery()
		}
		item.Uuid, err = uuid.Parse(uuidStr)
		if err != nil {
			repo.log.Error().Ctx(ctx).Err(err).Str("uuid", uuidStr).Msg("repository coupons list parse result uuid")
			return nil, errs.NewErrorBadQuery()
		}

		item.Description = descriptionSql.String

		list = append(list, item)
	}

	return list, nil
}

func (repo *CouponMariaDb) GetListTotal(ctx context.Context, params dto.GetCoupons) (uint32, error) {
	builder := squirrel.
		Select("COUNT(*) AS total").
		From(couponsTable)

	builder = repo.setListFilter(builder, params)

	sqlStr, args, err := builder.ToSql()

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Any("params", params).Msg("repository coupons list count sql")
		return 0, errs.NewErrorBadQuery()
	}

	row := repo.db.QueryRow(sqlStr, args...)

	var total uint32

	if err := row.Scan(&total); err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository coupons list count exec")
		return 0, errs.NewErrorBadQuery()
	}

	return total, nil
}

func (repo *CouponMariaDb) GetByUuid(ctx context.Context, uuidVal uuid.UUID) (dto.Coupon, error) {

	sqlStr, args, err := squirrel.
		Select("uuid", "title", "description", "promocode").
		From(couponsTable).
		Where(squirrel.Eq{"uuid": uuidVal.String()}).
		ToSql()

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("uuid", uuidVal.String()).Msg("repository get by id coupon sql")
		return dto.Coupon{}, errs.NewErrorBadQuery()
	}

	row := repo.db.QueryRow(sqlStr, args...)

	var item dto.Coupon
	var uuidStr string
	var descriptionSql sql.NullString
	if err := row.Scan(&uuidStr, &item.Title, &descriptionSql, &item.Promocode); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return dto.Coupon{}, errs.NewErrorNotFound("coupon not found")
		}
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository get by id coupon parse result")
		return dto.Coupon{}, errs.NewErrorBadQuery()
	}

	item.Uuid, err = uuid.Parse(uuidStr)
	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("uuid", uuidStr).Msg("repository get by id coupon parse result uuid")
		return dto.Coupon{}, errs.NewErrorBadQuery()
	}

	item.Description = descriptionSql.String

	return item, nil
}

func (repo *CouponMariaDb) GetByPromocode(ctx context.Context, promocode string) (dto.Coupon, error) {
	sqlStr, args, err := squirrel.
		Select("uuid", "title", "description", "promocode").
		From(couponsTable).
		Where(squirrel.Eq{"promocode": promocode}).
		ToSql()

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("promocode", promocode).Msg("repository get by promocode coupon sql")
		return dto.Coupon{}, errs.NewErrorBadQuery()
	}

	row := repo.db.QueryRow(sqlStr, args...)

	var item dto.Coupon
	var uuidStr string
	var descriptionSql sql.NullString
	if err := row.Scan(&uuidStr, &item.Title, &descriptionSql, &item.Promocode); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return dto.Coupon{}, errs.NewErrorNotFound("coupon not found")
		}
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository get by promocode coupon parse result")
		return dto.Coupon{}, errs.NewErrorBadQuery()
	}

	item.Uuid, err = uuid.Parse(uuidStr)
	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("uuid", uuidStr).Msg("repository get by promocode coupon parse result uuid")
		return dto.Coupon{}, errs.NewErrorBadQuery()
	}

	item.Description = descriptionSql.String

	return item, nil
}

func (repo *CouponMariaDb) DeleteByUuid(ctx context.Context, uuidVal uuid.UUID) error {
	sqlStr, args, err := squirrel.
		Delete(couponsTable).
		Where(squirrel.Eq{"uuid": uuidVal.String()}).
		ToSql()

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("uuid", uuidVal.String()).Msg("repository delete coupon sql")
		return errs.NewErrorBadQuery()
	}

	res, err := repo.db.Exec(sqlStr, args...)

	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository delete coupon sql exec")
		return errs.NewErrorBadQuery()
	}

	rowsCount, err := res.RowsAffected()
	if err != nil {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository delete coupon sql exec result")
		return errs.NewErrorBadQuery()
	}

	if rowsCount == 0 {
		repo.log.Error().Ctx(ctx).Err(err).Str("sql", sqlStr).Any("args", args).Msg("repository delete coupon no row affected")
		return errs.NewErrorBadQuery()
	}

	return nil
}

func (repo *CouponMariaDb) setListFilter(builder squirrel.SelectBuilder, params dto.GetCoupons) squirrel.SelectBuilder {
	if params.Title != "" {
		builder = builder.Where("title LIKE ?", fmt.Sprint("%", params.Title, "%"))
	}

	return builder
}
