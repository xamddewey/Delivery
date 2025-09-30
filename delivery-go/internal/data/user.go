package data

import (
	"context"
	"delivery-go/internal/biz"
	"delivery-go/internal/data/model"

	"github.com/go-kratos/kratos/v2/log"
)

type userRepo struct {
	data *Data
	log  *log.Helper
}

// NewUserRepo .
func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *userRepo) CreateUser(ctx context.Context, user *model.User) error {
	return r.data.db.WithContext(ctx).Create(user).Error
}

func (r *userRepo) GetUserByOpenid(ctx context.Context, openid string) (*model.User, error) {
	var user model.User
	err := r.data.db.WithContext(ctx).Where("openid = ?", openid).First(&user).Error
	return &user, err
}

func (r *userRepo) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	err := r.data.db.WithContext(ctx).First(&user, id).Error
	return &user, err
}
