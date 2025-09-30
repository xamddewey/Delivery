package biz

import (
	"context"
	"delivery-go/internal/data/model"

	"github.com/go-kratos/kratos/v2/log"
)

// UserRepo is a User repo.
type UserRepo interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetUserByOpenid(ctx context.Context, openid string) (*model.User, error)
	GetUserByID(ctx context.Context, id int64) (*model.User, error)
}

// UserUsecase is a User usecase.
type UserUsecase struct {
	repo UserRepo
	log  *log.Helper
}

// NewUserUsecase new a User usecase.
func NewUserUsecase(repo UserRepo, logger log.Logger) *UserUsecase {
	return &UserUsecase{repo: repo, log: log.NewHelper(logger)}
}

// WxLogin handles WeChat login
func (uc *UserUsecase) WxLogin(ctx context.Context, code string) (*model.User, error) {
	// TODO: Call WeChat API to get openid
	openid := "test_openid"

	user, err := uc.repo.GetUserByOpenid(ctx, openid)
	if err != nil {
		// User doesn't exist, create new user
		user = &model.User{
			Openid: openid,
		}
		if err := uc.repo.CreateUser(ctx, user); err != nil {
			return nil, err
		}
	}

	return user, nil
}

// GetUserByID retrieves user by ID
func (uc *UserUsecase) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	return uc.repo.GetUserByID(ctx, id)
}
