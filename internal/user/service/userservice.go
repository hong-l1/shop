package service

import (
	"context"

	"github.com/go-kratos/kratos/v3/errors"

	pb "shop/api/user/v1"
	"shop/internal/pkg/jwt"
	"shop/internal/user/biz"
	"shop/internal/user/conf"
)

type UserServiceService struct {
	pb.UnimplementedUserServiceServer
	userUc *biz.UserUsecase
	auth   *conf.Auth
}

func NewUserServiceService(userUc *biz.UserUsecase, auth *conf.Auth) *UserServiceService {
	return &UserServiceService{userUc: userUc, auth: auth}
}

// HasAdmin checks if any admin user exists in the system.
func (s *UserServiceService) HasAdmin(ctx context.Context) (bool, error) {
	return s.userUc.HasAdmin(ctx)
}

// userToBase converts a biz.User to a pb.UserInfoBase.
func userToBase(u *biz.User) *pb.UserInfoBase {
	return &pb.UserInfoBase{
		Id:     u.ID,
		Name:   u.Name,
		Avatar: u.Avatar,
		Sex:    u.Sex,
		Role:   u.Role,
	}
}

// Login authenticates a user by name and password.
func (s *UserServiceService) Login(ctx context.Context, req *pb.UserInfoLoginReq) (*pb.UserInfoLoginRes, error) {
	user, err := s.userUc.Login(ctx, req.GetName(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	token, err := jwt.GenerateToken(
		user.ID, user.Name, user.Role,
		s.auth.GetJwt().GetSecret(),
		s.auth.GetJwt().GetExpireIn(),
	)
	if err != nil {
		return nil, errors.InternalServer("JWT_ERROR", "failed to generate token")
	}
	return &pb.UserInfoLoginRes{
		Type:     "Bearer",
		Token:    token,
		ExpireIn: uint32(s.auth.GetJwt().GetExpireIn()),
		Role:     user.Role,
	}, nil
}

// UserRegister creates a new user account.
func (s *UserServiceService) UserRegister(ctx context.Context, req *pb.UserRegisterReq) (*pb.UserRegisterRes, error) {
	user, err := s.userUc.Register(ctx, &biz.User{
		Name:         req.GetName(),
		Password:     req.GetPassword(),
		Avatar:       req.GetAvatar(),
		Sex:          req.GetSex(),
		Role:         "user",
		SecretAnswer: req.GetSecretAnswer(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.UserRegisterRes{Id: user.ID}, nil
}

// AdminRegister creates a user account with a specified role.
func (s *UserServiceService) AdminRegister(ctx context.Context, req *pb.AdminRegisterReq) (*pb.AdminRegisterRes, error) {
	user, err := s.userUc.Register(ctx, &biz.User{
		Name:         req.GetName(),
		Password:     req.GetPassword(),
		Avatar:       req.GetAvatar(),
		Sex:          req.GetSex(),
		Role:         "admin",
		SecretAnswer: req.GetSecretAnswer(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.AdminRegisterRes{Id: user.ID}, nil
}

// UpdatePassword updates a user's password after verifying the secret answer.
func (s *UserServiceService) UpdatePassword(ctx context.Context, req *pb.UserInfoUpdatePasswordReq) (*pb.UserInfoUpdatePasswordRes, error) {
	if err := s.userUc.UpdatePassword(ctx, req.GetId(), req.GetAnswer(), req.GetPassword()); err != nil {
		return nil, err
	}
	return &pb.UserInfoUpdatePasswordRes{Id: req.GetId()}, nil
}

// UpdateInfo updates user profile information.
func (s *UserServiceService) UpdateInfo(ctx context.Context, req *pb.UserInfoUpdateReq) (*pb.UserInfoUpdateRes, error) {
	info := req.GetUserInfo()
	if err := s.userUc.UpdateInfo(ctx, &biz.User{
		ID:     info.GetId(),
		Name:   info.GetName(),
		Avatar: info.GetAvatar(),
		Sex:    info.GetSex(),
	}); err != nil {
		return nil, err
	}
	return &pb.UserInfoUpdateRes{Id: info.GetId()}, nil
}

// GetUserInfo returns user information by ID.
func (s *UserServiceService) GetUserInfo(ctx context.Context, req *pb.UserInfoReq) (*pb.UserInfoRes, error) {
	user, err := s.userUc.GetUserInfo(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &pb.UserInfoRes{UserInfo: userToBase(user)}, nil
}
