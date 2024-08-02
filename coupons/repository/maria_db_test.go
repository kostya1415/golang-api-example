package repository

import (
	"context"
	"coupons/coupons/dto"
	"coupons/coupons/errs"
	"coupons/internal/helper"
	"coupons/internal/logger"
	"database/sql/driver"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"log"
	"testing"
)

func TestCouponRepo_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		log.Fatalf("test db mock: %e", err)
	}

	ctx := context.Background()
	repo := NewCouponMariaDb(db, logger.NewLogger(zerolog.DebugLevel))

	type expectation struct {
		err error
		sql func()
	}

	tests := map[string]struct {
		request  dto.CreateCoupon
		expected expectation
	}{
		"success": {
			request: dto.CreateCoupon{
				Title:       "-30% на крем от загара",
				Description: "Скидка -30% на все товары категории \"Крем от загара\". Промокод не суммируется с другими скидками",
				Promocode:   "ЛЕТО-2024-SUMMER",
			},
			expected: expectation{
				err: nil,
				sql: func() {
					mock.
						ExpectQuery(`INSERT INTO coupons \(uuid,title,description,promocode\) VALUES \(\?,\?,\?,\?\) RETURNING uuid`).
						WithArgs(helper.AnyUuid{}, "-30% на крем от загара", "Скидка -30% на все товары категории \"Крем от загара\". Промокод не суммируется с другими скидками", "ЛЕТО-2024-SUMMER").
						WillReturnRows(sqlmock.NewRows([]string{"uuid"}).AddRow(uuid.New().String()))
				},
			},
		},
		"failed_empty_result": {
			request: dto.CreateCoupon{
				Title:       "-30% на крем от загара",
				Description: "",
				Promocode:   "ЛЕТО-2024-SUMMER",
			},
			expected: expectation{
				err: errs.NewErrorBadQuery("repository create coupon result scan"),
				sql: func() {
					mock.
						ExpectQuery(`INSERT INTO coupons \(uuid,title,description,promocode\) VALUES \(\?,\?,\?,\?\) RETURNING uuid`).
						WithArgs(helper.AnyUuid{}, "-30% на крем от загара", "", "ЛЕТО-2024-SUMMER").
						WillReturnRows(sqlmock.NewRows([]string{"uuid"}))
				},
			},
		},
		"failed_sql_error": {
			request: dto.CreateCoupon{
				Title:       "-30% на крем от загара",
				Description: "",
				Promocode:   "ЛЕТО-2024-SUMMER",
			},
			expected: expectation{
				err: errs.NewErrorBadQuery("repository create coupon result scan"),
				sql: func() {
					mock.
						ExpectQuery(`INSERT INTO coupons \(uuid,title,description,promocode\) VALUES \(\?,\?,\?,\?\) RETURNING uuid`).
						WithArgs(helper.AnyUuid{}, "-30% на крем от загара", "", "ЛЕТО-2024-SUMMER").
						WillReturnError(errors.New("some error"))
				},
			},
		},
		"failed_invalid_uuid": {
			request: dto.CreateCoupon{
				Title:       "-30% на крем от загара",
				Description: "",
				Promocode:   "ЛЕТО-2024-SUMMER",
			},
			expected: expectation{
				err: errs.NewErrorBadQuery("repository create coupon result scan uuid"),
				sql: func() {
					mock.
						ExpectQuery(`INSERT INTO coupons \(uuid,title,description,promocode\) VALUES \(\?,\?,\?,\?\) RETURNING uuid`).
						WithArgs(helper.AnyUuid{}, "-30% на крем от загара", "", "ЛЕТО-2024-SUMMER").
						WillReturnRows(sqlmock.NewRows([]string{"uuid"}).AddRow("some invalid uuid"))
				},
			},
		},
	}

	for scenario, tt := range tests {
		t.Run(scenario, func(t *testing.T) {
			tt.expected.sql()
			if _, err := repo.Create(ctx, tt.request); err != nil {
				if tt.expected.err == nil {
					t.Errorf("Err -> \nWant: none\nGot: %q\n", err)
				} else if err = helper.TestCompErrs(err, tt.expected.err); err != nil {
					t.Error(err.Error())
				}
			}
		})
	}
}

func TestCouponRepo_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		log.Fatalf("test db mock: %e", err)
	}

	ctx := context.Background()
	repo := NewCouponMariaDb(db, logger.NewLogger(zerolog.DebugLevel))

	type expectation struct {
		err error
		sql func()
	}

	tests := map[string]struct {
		request  dto.EditCoupon
		expected expectation
	}{
		"success_full_request": {
			request: dto.EditCoupon{
				Uuid:        uuid.MustParse("1a37bfa8-1cbc-4327-afb7-9d2591a5800e"),
				Title:       helper.PStr("-30% на крем от загара"),
				Description: helper.PStr("Скидка -30% на все товары категории \"Крем от загара\". Промокод не суммируется с другими скидками"),
				Promocode:   helper.PStr("ЛЕТО-2024-SUMMER"),
			},
			expected: expectation{
				err: nil,
				sql: func() {
					mock.
						ExpectExec(`UPDATE coupons SET title = \?, description = \?, promocode = \? WHERE uuid = \?`).
						WithArgs("-30% на крем от загара", "Скидка -30% на все товары категории \"Крем от загара\". Промокод не суммируется с другими скидками", "ЛЕТО-2024-SUMMER", "1a37bfa8-1cbc-4327-afb7-9d2591a5800e").
						WillReturnResult(sqlmock.NewResult(1, 1))
				},
			},
		},
		"success_partially_request": {
			request: dto.EditCoupon{
				Uuid:  uuid.MustParse("1a37bfa8-1cbc-4327-afb7-9d2591a5800e"),
				Title: helper.PStr("-30% на крем от загара"),
			},
			expected: expectation{
				err: nil,
				sql: func() {
					mock.
						ExpectExec(`UPDATE coupons SET title = \? WHERE uuid = \?`).
						WithArgs("-30% на крем от загара", "1a37bfa8-1cbc-4327-afb7-9d2591a5800e").
						WillReturnResult(sqlmock.NewResult(1, 1))
				},
			},
		},
		"failed_empty_request": {
			request: dto.EditCoupon{
				Uuid: uuid.MustParse("1a37bfa8-1cbc-4327-afb7-9d2591a5800e"),
			},
			expected: expectation{
				err: errs.NewErrorBadQuery("repository empty coupon update data"),
				sql: func() {},
			},
		},
		"failed_empty_uuid": {
			request: dto.EditCoupon{
				Title:       helper.PStr("-30% на крем от загара"),
				Description: helper.PStr("Скидка -30% на все товары категории \"Крем от загара\". Промокод не суммируется с другими скидками"),
				Promocode:   helper.PStr("ЛЕТО-2024-SUMMER"),
			},
			expected: expectation{
				err: errs.NewErrorBadQuery("repository empty coupon update uuid"),
				sql: func() {},
			},
		},
		"failed_sql": {
			request: dto.EditCoupon{
				Uuid:        uuid.MustParse("1a37bfa8-1cbc-4327-afb7-9d2591a5800e"),
				Title:       helper.PStr("-30% на крем от загара"),
				Description: helper.PStr("Скидка -30% на все товары категории \"Крем от загара\". Промокод не суммируется с другими скидками"),
				Promocode:   helper.PStr("ЛЕТО-2024-SUMMER"),
			},
			expected: expectation{
				err: errs.NewErrorBadQuery("repository update coupon sql exec"),
				sql: func() {
					mock.
						ExpectExec(`UPDATE coupons SET title = \?, description = \?, promocode = \? WHERE uuid = \?`).
						WithArgs("-30% на крем от загара", "Скидка -30% на все товары категории \"Крем от загара\". Промокод не суммируется с другими скидками", "ЛЕТО-2024-SUMMER", "1a37bfa8-1cbc-4327-afb7-9d2591a5800e").
						WillReturnError(errors.New("some error"))
				},
			},
		},
	}

	for scenario, tt := range tests {
		t.Run(scenario, func(t *testing.T) {
			tt.expected.sql()
			if err := repo.Update(ctx, tt.request); err != nil {
				if tt.expected.err == nil {
					t.Errorf("Err -> \nWant: none\nGot: %q\n", err)
				} else if err = helper.TestCompErrs(err, tt.expected.err); err != nil {
					t.Error(err.Error())
				}
			}
		})
	}
}

func TestCouponRepo_GetList(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		log.Fatalf("test db mock: %e", err)
	}

	ctx := context.Background()
	repo := NewCouponMariaDb(db, logger.NewLogger(zerolog.DebugLevel))

	type expectation struct {
		response []dto.Coupon
		err      error
		sql      func()
	}

	tests := map[string]struct {
		request  dto.GetCoupons
		expected expectation
	}{
		"success_full_first_page": {
			request: dto.GetCoupons{
				Page:  1,
				Limit: 10,
				Title: "Test",
			},
			expected: expectation{
				response: []dto.Coupon{
					{
						Title:       "Test-купон-1",
						Description: "Test-Описание-1",
						Promocode:   "Test-промокод-1",
					},
					{
						Title:       "Test-купон-2",
						Description: "",
						Promocode:   "Test-промокод-2",
					},
					{
						Title:       "",
						Description: "",
						Promocode:   "",
					},
				},
				err: nil,
				sql: func() {
					mock.
						ExpectQuery(`SELECT uuid, title, description, promocode FROM coupons WHERE title LIKE \? LIMIT 10 OFFSET 0`).
						WithArgs("%Test%").
						WillReturnRows(
							sqlmock.
								NewRows([]string{"uuid", "title", "description", "promocode"}).
								AddRows(
									[]driver.Value{uuid.New().String(), "Test-купон-1", "Test-Описание-1", "Test-промокод-1"},
									[]driver.Value{uuid.New().String(), "Test-купон-2", "", "Test-промокод-2"},
									[]driver.Value{uuid.New().String(), "", "", ""},
								),
						)
				},
			},
		},
		"success_empty_next_page": {
			request: dto.GetCoupons{
				Page:  3,
				Limit: 20,
			},
			expected: expectation{
				response: []dto.Coupon{},
				err:      nil,
				sql: func() {
					mock.
						ExpectQuery(`SELECT uuid, title, description, promocode FROM coupons LIMIT 20 OFFSET 40`).
						WillReturnRows(sqlmock.NewRows([]string{"uuid", "title", "description", "promocode"}))
				},
			},
		},
		"failed_empty_request": {
			request: dto.GetCoupons{},
			expected: expectation{
				response: []dto.Coupon{},
				err:      errs.NewErrorBadQuery("repository coupons list params"),
				sql:      func() {},
			},
		},
		"failed_sql": {
			request: dto.GetCoupons{
				Page:  1,
				Limit: 10,
				Title: "Test",
			},
			expected: expectation{
				response: []dto.Coupon{},
				err:      errs.NewErrorBadQuery("repository coupons list exec result"),
				sql: func() {
					mock.
						ExpectQuery(`SELECT uuid, title, description, promocode FROM coupons LIMIT 20 OFFSET 40`).
						WillReturnError(errors.New("some error"))
				},
			},
		},
		"failed_invalid_response": {
			request: dto.GetCoupons{
				Page:  1,
				Limit: 10,
				Title: "Test",
			},
			expected: expectation{
				response: []dto.Coupon{},
				err:      errs.NewErrorBadQuery("repository coupons list parse result uuid"),
				sql: func() {
					mock.
						ExpectQuery(`SELECT uuid, title, description, promocode FROM coupons LIMIT 20 OFFSET 40`).
						WillReturnRows(
							sqlmock.
								NewRows([]string{"uuid", "title", "description", "promocode"}).
								AddRows(
									[]driver.Value{uuid.New().String(), "Test-купон-1", "Test-Описание-1", "Test-промокод-1"},
									[]driver.Value{uuid.New().String(), "Test-купон-2", "", "Test-промокод-2"},
									[]driver.Value{"invalid uuid", "", "", ""},
								),
						)
				},
			},
		},
	}

	for scenario, tt := range tests {
		t.Run(scenario, func(t *testing.T) {
			tt.expected.sql()
			res, err := repo.GetList(ctx, tt.request)
			if err != nil {
				if tt.expected.err == nil {
					t.Errorf("Err -> \nWant: none\nGot: %q\n", err)
				} else if err = helper.TestCompErrs(err, tt.expected.err); err != nil {
					t.Error(err.Error())
				}
			}
			if len(res) != len(tt.expected.response) {
				t.Errorf("Out length -> \nWant: %d\nGot : %d", len(res), len(tt.expected.response))
			}
			for i, coupon := range res {
				expCoupon := tt.expected.response[i]
				if coupon.Uuid.String() == "" ||
					expCoupon.Title != coupon.Title ||
					expCoupon.Description != coupon.Description ||
					expCoupon.Promocode != coupon.Promocode {
					t.Errorf("Out -> \nWant: %q\nGot : %q", expCoupon, coupon)
				}
			}
		})
	}
}
