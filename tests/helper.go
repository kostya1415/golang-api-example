package tests

import (
	"context"
	"coupons/coupons/controller"
	"coupons/coupons/coupons_gen"
	"coupons/coupons/repository"
	"coupons/coupons/usercase"
	"coupons/internal/logger"
	"coupons/internal/validator"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/test/bufconn"
	"log"
	"net"
)

type AnyUuid struct{}

func (a AnyUuid) Match(v driver.Value) bool {
	uuidStr, ok := v.(string)
	if !ok {
		return false
	}
	_, err := uuid.Parse(uuidStr)

	return err == nil
}

func compareErrors(e error, exp error) error {
	if e.Error() != exp.Error() {
		return errors.New(fmt.Sprintf("Err (incompatible messages) -> \nWant: %q\nGot: %q\n", exp, e))
	}

	return nil
}

func server(db *sql.DB) coupons_gen.GrpcCouponsServiceClient {
	validate, err := validator.NewValidator()
	if err != nil {
		log.Fatalf("test validator init: %e", err)
	}

	s := grpc.NewServer()

	zerolog.SetGlobalLevel(zerolog.Disabled)
	repo := repository.NewCouponMariaDb(db, logger.NewLogger())
	uc := usercase.NewCouponUserCase(repo)
	c := controller.NewCouponController(uc, validate)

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
