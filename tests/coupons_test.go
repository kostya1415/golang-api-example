package tests

import (
	"context"
	"coupons/coupons/coupons_gen"
	"coupons/internal/helper"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"log"
	"testing"
)

func TestCouponsService_CreateCoupon(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		log.Fatalf("test db mock: %e", err)
	}

	client := server(db)
	ctx := context.Background()

	type expectation struct {
		response *coupons_gen.CouponResponse
		err      error
		sql      func()
	}

	tests := map[string]struct {
		request  *coupons_gen.CreateCouponRequest
		expected expectation
	}{
		"success": {
			request: &coupons_gen.CreateCouponRequest{
				Title:       "-25% на первый и повторные онлайн-заказы",
				Description: helper.PStr("Небольшое описание"),
				Promocode:   "RADUGA1234",
			},
			expected: expectation{
				response: &coupons_gen.CouponResponse{
					Title:       "-25% на первый и повторные онлайн-заказы",
					Description: "Небольшое описание",
					Promocode:   "RADUGA1234",
				},
				err: nil,
				sql: func() {
					uuidStr := uuid.New().String()
					mock.
						ExpectQuery("SELECT uuid, title, description, promocode FROM coupons WHERE promocode = ?").
						WithArgs("RADUGA1234").
						WillReturnRows(sqlmock.NewRows([]string{"uuid", "title", "description", "promocode"}))
					mock.
						ExpectQuery(`INSERT INTO coupons \(uuid,title,description,promocode\) VALUES \(\?,\?,\?,\?\) RETURNING uuid`).
						WithArgs(AnyUuid{}, "-25% на первый и повторные онлайн-заказы", "Небольшое описание", "RADUGA1234").
						WillReturnRows(sqlmock.NewRows([]string{"uuid"}).AddRow(uuidStr))
					mock.
						ExpectQuery("SELECT uuid, title, description, promocode FROM coupons WHERE uuid = ?").
						WithArgs(uuidStr).
						WillReturnRows(sqlmock.NewRows([]string{"uuid", "title", "description", "promocode"}).AddRow(uuidStr, "-25% на первый и повторные онлайн-заказы", "Небольшое описание", "RADUGA1234"))

				},
			},
		},
		"success_without_desc": {
			request: &coupons_gen.CreateCouponRequest{
				Title:       "-30% на крем от загара",
				Description: nil,
				Promocode:   "LETO2024",
			},
			expected: expectation{
				response: &coupons_gen.CouponResponse{
					Title:       "-30% на крем от загара",
					Description: "",
					Promocode:   "LETO2024",
				},
				err: nil,
				sql: func() {
					uuidStr := uuid.New().String()
					mock.
						ExpectQuery("SELECT uuid, title, description, promocode FROM coupons WHERE promocode = ?").
						WithArgs("LETO2024").
						WillReturnRows(sqlmock.NewRows([]string{"uuid", "title", "description", "promocode"}))
					mock.
						ExpectQuery(`INSERT INTO coupons \(uuid,title,description,promocode\) VALUES \(\?,\?,\?,\?\) RETURNING uuid`).
						WithArgs(AnyUuid{}, "-30% на крем от загара", "", "LETO2024").
						WillReturnRows(sqlmock.NewRows([]string{"uuid"}).AddRow(uuidStr))
					mock.
						ExpectQuery("SELECT uuid, title, description, promocode FROM coupons WHERE uuid = ?").
						WithArgs(uuidStr).
						WillReturnRows(sqlmock.NewRows([]string{"uuid", "title", "description", "promocode"}).AddRow(uuidStr, "-30% на крем от загара", "", "LETO2024"))

				},
			},
		},
	}

	for scenario, tt := range tests {
		t.Run(scenario, func(t *testing.T) {
			tt.expected.sql()
			out, err := client.CreateCoupon(ctx, tt.request)
			if err != nil {
				if tt.expected.err == nil {
					t.Errorf("Err -> \nWant: none\nGot: %q\n", err)
				} else if tt.expected.err.Error() != err.Error() {
					t.Errorf("Err -> \nWant: %q\nGot: %q\n", tt.expected.err, err)
				}
			} else {
				if _, err := uuid.Parse(out.Id); err != nil ||
					tt.expected.response.Title != out.Title ||
					tt.expected.response.Description != out.Description ||
					tt.expected.response.Promocode != out.Promocode {
					t.Errorf("Out -> \nWant: %q\nGot : %q", tt.expected.response, out)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}
