package identity_controller

import (
	"context"

	identityv1 "github.com/callmhejerry/go-sms/gen/go_sms/identity/v1"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_service "github.com/callmhejerry/go-sms/internal/identity/services"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthGrpcController struct {
	service *identity_service.AuthService
}

func NewAuthGrpcController(
	service *identity_service.AuthService,
) identityv1connect.AuthServiceHandler {
	return &AuthGrpcController{service: service}
}

func (a *AuthGrpcController) SignUp(ctx context.Context, request *identityv1.SignUpRequest) (*identityv1.SignUpResponse, error) {
	user, err := a.service.SignUp(ctx, request.Email, request.Password)
	if err != nil {
		return nil, err
	}
	session, err := a.service.StartSession(ctx, *user)
	if err != nil {
		return nil, err
	}
	return &identityv1.SignUpResponse{
		Session: toSession(session),
	}, nil
}

func (a *AuthGrpcController) Login(
	ctx context.Context,
	request *identityv1.LoginRequest,
) (*identityv1.LoginResponse, error) {
	session, err := a.service.Login(ctx, request.Email, request.Password)
	if err != nil {
		return nil, err
	}
	return &identityv1.LoginResponse{
		Session: toSession(session),
	}, nil
}

func toSession(session *identity_domain.SessionEntity) *identityv1.Session {
	return &identityv1.Session{
		SessionToken:  session.Token,
		UserId:        string(session.UserId[:]),
		UserEmail:     session.UserEmail,
		ExpiresAt:     timestamppb.New(session.ExpiresAt),
		EmailVerified: session.Verified,
	}
}
