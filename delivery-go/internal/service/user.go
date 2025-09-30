package service

import (
	"context"
	v1 "delivery-go/api/user/v1"
	"delivery-go/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

// UserService is a user service.
type UserService struct {
	v1.UnimplementedUserServer

	uc  *biz.UserUsecase
	log *log.Helper
}

// NewUserService new a user service.
func NewUserService(uc *biz.UserUsecase, logger log.Logger) *UserService {
	return &UserService{uc: uc, log: log.NewHelper(logger)}
}

// WxLogin implements user login via WeChat
func (s *UserService) WxLogin(ctx context.Context, req *v1.WxLoginRequest) (*v1.WxLoginReply, error) {
	user, err := s.uc.WxLogin(ctx, req.Code)
	if err != nil {
		return nil, err
	}

	// TODO: Generate JWT token
	token := "generated-jwt-token"

	return &v1.WxLoginReply{
		Id:     user.ID,
		Openid: user.Openid,
		Token:  token,
	}, nil
}

// GetUserInfo returns user information
func (s *UserService) GetUserInfo(ctx context.Context, req *v1.GetUserInfoRequest) (*v1.GetUserInfoReply, error) {
	// TODO: Get user ID from context (JWT)
	userID := int64(1)

	user, err := s.uc.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &v1.GetUserInfoReply{
		Id:     user.ID,
		Openid: user.Openid,
		Name:   user.Name,
		Phone:  user.Phone,
		Sex:    user.Sex,
		Avatar: user.Avatar,
	}, nil
}
