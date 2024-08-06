package controller

import (
	"context"
	"coupons/coupons/coupons_gen"
	"coupons/coupons/errs"
	"coupons/coupons/repository"
	"coupons/coupons/usercase"
	"coupons/internal/helper"
	"coupons/internal/logger"
	"coupons/internal/validator"
	"database/sql"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/test/bufconn"
	"log"
	"net"
	"testing"
)

func server(db *sql.DB) coupons_gen.GrpcCouponsServiceClient {
	validate, err := validator.NewValidator()
	if err != nil {
		log.Fatalf("test validator init: %e", err)
	}

	s := grpc.NewServer()

	repo := repository.NewCouponMariaDb(db, logger.NewLogger(zerolog.Disabled))
	uc := usercase.NewCouponUserCase(repo)
	c := NewCouponController(uc, validate)

	coupons_gen.RegisterGrpcCouponsServiceServer(s, &c)

	listener := bufconn.Listen(1024 * 1024)

	go func() {
		if err := s.Serve(listener); err != nil {
			log.Fatalf("test grpc server run: %e", err)
		}
	}()

	resolver.SetDefaultScheme("passthrough")

	conn, err := grpc.NewClient("bufnet", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
		return listener.Dial()
	}), grpc.WithInsecure())
	if err != nil {
		log.Fatalf("test dial: %e", err)
	}

	return coupons_gen.NewGrpcCouponsServiceClient(conn)
}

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
						WithArgs(helper.AnyUuid{}, "-25% на первый и повторные онлайн-заказы", "Небольшое описание", "RADUGA1234").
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
						WithArgs(helper.AnyUuid{}, "-30% на крем от загара", "", "LETO2024").
						WillReturnRows(sqlmock.NewRows([]string{"uuid"}).AddRow(uuidStr))
					mock.
						ExpectQuery("SELECT uuid, title, description, promocode FROM coupons WHERE uuid = ?").
						WithArgs(uuidStr).
						WillReturnRows(sqlmock.NewRows([]string{"uuid", "title", "description", "promocode"}).AddRow(uuidStr, "-30% на крем от загара", "", "LETO2024"))

				},
			},
		},
		"failed_without_title": {
			request: &coupons_gen.CreateCouponRequest{
				Title:       "",
				Description: nil,
				Promocode:   "LETO2024",
			},
			expected: expectation{
				response: nil,
				err:      errs.NewErrorInvalidData("rpc error: code = InvalidArgument desc = Title is a required field"),
				sql:      func() {},
			},
		},
		"failed_duplicate_promocode": {
			request: &coupons_gen.CreateCouponRequest{
				Title:       "-30% на крем от загара",
				Description: nil,
				Promocode:   "LETO2024",
			},
			expected: expectation{
				response: nil,
				err:      errs.NewErrorAlreadyExists("rpc error: code = AlreadyExists desc = coupon with this promocode already exists"),
				sql: func() {
					uuidStr := uuid.New().String()
					mock.
						ExpectQuery("SELECT uuid, title, description, promocode FROM coupons WHERE promocode = ?").
						WithArgs("LETO2024").
						WillReturnRows(sqlmock.NewRows([]string{"uuid", "title", "description", "promocode"}).AddRow(uuidStr, "Тест-заголовок", "Тест-описание", "LETO2024"))
				},
			},
		},
		"failed_database_error": {
			request: &coupons_gen.CreateCouponRequest{
				Title:       "-30% на крем от загара",
				Description: nil,
				Promocode:   "LETO2024",
			},
			expected: expectation{
				response: nil,
				err:      errors.New("rpc error: code = Internal desc = uc coupon create conflict check"),
				sql: func() {
					mock.
						ExpectQuery("SELECT uuid, title, description, promocode FROM coupons WHERE promocode = ?").
						WithArgs("LETO2024").
						WillReturnError(errors.New("connect error"))
				},
			},
		},
	}

	for scenario, tt := range tests {
		t.Run(scenario, func(t *testing.T) {
			tt.expected.sql()
			if out, err := client.CreateCoupon(ctx, tt.request); err != nil {
				if tt.expected.err == nil {
					t.Errorf("Err -> \nWant: none\nGot: %q\n", err)
				} else if err = helper.TestCompErrs(err, tt.expected.err); err != nil {
					t.Error(err.Error())
				}
			} else if tt.expected.err != nil {
				t.Errorf("Err -> \nWant: %q\nGot: none\n", tt.expected.err)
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
