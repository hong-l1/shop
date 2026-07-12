package service

import (
	"context"

	pb "shop/api/user/v1"
)

type UserServiceService struct {
	pb.UnimplementedUserServiceServer
}

func NewUserServiceService() *UserServiceService {
	return &UserServiceService{}
}

func (s *UserServiceService) Login(ctx context.Context, req *pb.UserInfoLoginReq) (*pb.UserInfoLoginRes, error) {
    return &pb.UserInfoLoginRes{}, nil
}
func (s *UserServiceService) UserRegister(ctx context.Context, req *pb.UserRegisterReq) (*pb.UserRegisterRes, error) {
    return &pb.UserRegisterRes{}, nil
}
func (s *UserServiceService) WxLogin(ctx context.Context, req *pb.WxLoginReq) (*pb.WxLoginRes, error) {
    return &pb.WxLoginRes{}, nil
}
func (s *UserServiceService) WxRegister(ctx context.Context, req *pb.WxRegisterReq) (*pb.WxRegisterRes, error) {
    return &pb.WxRegisterRes{}, nil
}
func (s *UserServiceService) UpdatePassword(ctx context.Context, req *pb.UserInfoUpdatePasswordReq) (*pb.UserInfoUpdatePasswordRes, error) {
    return &pb.UserInfoUpdatePasswordRes{}, nil
}
func (s *UserServiceService) UpdateInfo(ctx context.Context, req *pb.UserInfoUpdateReq) (*pb.UserInfoUpdateRes, error) {
    return &pb.UserInfoUpdateRes{}, nil
}
func (s *UserServiceService) GetUserInfo(ctx context.Context, req *pb.UserInfoReq) (*pb.UserInfoRes, error) {
    return &pb.UserInfoRes{}, nil
}
