package service

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	jwtv5 "github.com/golang-jwt/jwt/v5"

	pb "shop/api/user/v1"
	"shop/internal/user/biz"
	"shop/internal/user/conf"
)

// Claims is the custom JWT claims stored in context.
type Claims struct {
	jwtv5.RegisteredClaims
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type UserServiceService struct {
	pb.UnimplementedUserServiceServer
	userUc *biz.UserUsecase
	auth   *conf.Auth
}

func NewUserServiceService(userUc *biz.UserUsecase, auth *conf.Auth) *UserServiceService {
	return &UserServiceService{userUc: userUc, auth: auth}
}

// generateJWT creates a signed JWT token string.
func (s *UserServiceService) generateJWT(userID int64, username, role string) (string, error) {
	now := time.Now()
	expireIn := s.auth.GetJwt().GetExpireIn()
	claims := &Claims{
		RegisteredClaims: jwtv5.RegisteredClaims{
			IssuedAt:  jwtv5.NewNumericDate(now),
			ExpiresAt: jwtv5.NewNumericDate(now.Add(time.Duration(expireIn) * time.Second)),
		},
		UserID:   userID,
		Username: username,
		Role:     role,
	}
	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.auth.GetJwt().GetSecret()))
}

// userToBase converts a biz.User to a pb.UserInfoBase.
func userToBase(u *biz.User) *pb.UserInfoBase {
	if u == nil {
		return nil
	}
	return &pb.UserInfoBase{
		Id:     u.ID,
		Name:   u.Name,
		Avatar: u.Avatar,
		Sex:    u.Sex,
		Phone:  u.Phone,
		Role:   u.Role,
	}
}

// Login authenticates a user by name and password.
func (s *UserServiceService) Login(ctx context.Context, req *pb.UserInfoLoginReq) (*pb.UserInfoLoginRes, error) {
	user, err := s.userUc.Login(ctx, req.GetName(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	token, err := s.generateJWT(user.ID, user.Name, user.Role)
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
	if info == nil {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "user_info is required")
	}
	if err := s.userUc.UpdateInfo(ctx, &biz.User{
		ID:     info.GetId(),
		Name:   info.GetName(),
		Avatar: info.GetAvatar(),
		Sex:    info.GetSex(),
		Phone:  info.GetPhone(),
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
