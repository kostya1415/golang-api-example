package controller

import (
	"context"
	"coupons/coupons/coupons_gen"
	"coupons/coupons/dto"
	"coupons/coupons/errs"
	"coupons/coupons/usercase"
)

const (
	defLimit uint32 = 10
)

type CouponController struct {
	ucCoupons usercase.CouponUserCase
}

func NewCouponController(ucCoupons usercase.CouponUserCase) CouponController {
	return CouponController{ucCoupons: ucCoupons}
}

func (s *CouponController) CreateCoupon(ctx context.Context, request *coupons_gen.CreateCouponRequest) (*coupons_gen.CouponResponse, error) {

	requestGrpcDto := dto.NewCreateCouponRequest(request)
	if err := requestGrpcDto.Validate(); err != nil {
		return nil, err
	}

	requestDto, err := requestGrpcDto.ToEntity()
	if err != nil {
		return nil, err
	}

	responseDto, err := s.ucCoupons.Create(ctx, requestDto)
	if err != nil {
		return nil, err
	}

	responseDtoGrpc, err := responseDto.ToGrpc()
	if err != nil {
		return nil, err
	}

	return responseDtoGrpc, nil
}

func (s *CouponController) GetCoupon(ctx context.Context, request *coupons_gen.GetCouponRequest) (*coupons_gen.CouponResponse, error) {

	requestGrpcDto := dto.NewGetCouponRequest(request)
	if err := requestGrpcDto.Validate(); err != nil {
		return nil, err
	}

	uuidVal, err := requestGrpcDto.ToUuid()
	if err != nil {
		return nil, err
	}

	responseDto, err := s.ucCoupons.GetByUuid(ctx, uuidVal)
	if err != nil {
		return nil, err
	}

	responseDtoGrpc, err := responseDto.ToGrpc()
	if err != nil {
		return nil, err
	}

	return responseDtoGrpc, nil
}

func (s *CouponController) GetCoupons(ctx context.Context, request *coupons_gen.GetCouponsRequest) (*coupons_gen.CouponListPaginationResponse, error) {

	requestGrpcDto := dto.NewGetCouponsRequest(request)
	if err := requestGrpcDto.Validate(); err != nil {
		return nil, err
	}

	requestDto, err := requestGrpcDto.ToEntity(defLimit)
	if err != nil {
		return nil, err
	}

	responseDto, err := s.ucCoupons.GetList(ctx, requestDto)
	if err != nil {
		return nil, err
	}

	responseDtoGrpc, err := responseDto.ToGrpc()
	if err != nil {
		return nil, err
	}

	return responseDtoGrpc, nil
}

func (s *CouponController) EditCoupon(ctx context.Context, request *coupons_gen.EditCouponRequest) (*coupons_gen.CouponResponse, error) {

	requestGrpcDto := dto.NewEditCouponRequest(request)
	if err := requestGrpcDto.Validate(); err != nil {
		return nil, err
	}

	requestDto, err := requestGrpcDto.ToEntity()
	if err != nil {
		return nil, err
	}

	responseDto, err := s.ucCoupons.Update(ctx, requestDto)
	if err != nil {
		return nil, err
	}

	responseDtoGrpc, err := responseDto.ToGrpc()
	if err != nil {
		return nil, err
	}

	return responseDtoGrpc, nil
}

func (s *CouponController) DeleteCoupon(ctx context.Context, request *coupons_gen.DeleteCouponRequest) (*coupons_gen.DeletedResponse, error) {

	requestGrpcDto := dto.NewDeleteCouponRequest(request)
	if err := requestGrpcDto.Validate(); err != nil {
		return nil, err
	}

	uuidVal, err := requestGrpcDto.ToUuid()
	if err != nil {
		return nil, errs.NewErrorInvalidData("invalid uuid")
	}

	if err := s.ucCoupons.Delete(ctx, uuidVal); err != nil {
		return nil, err
	}

	return &coupons_gen.DeletedResponse{Success: true}, nil
}
