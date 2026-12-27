package identity_controller

import (
	"context"
	"errors"
	"uuid"

	identityv1 "github.com/callmhejerry/go-sms/gen/go_sms/identity/v1"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_service "github.com/callmhejerry/go-sms/internal/identity/services"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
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
	session, err := a.service.SignUp(ctx, request.Email, request.Password)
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

func (a *AuthGrpcController) EmailVerification(
	ctx context.Context,
	request *identityv1.EmailVerificationRequest,
) (*identityv1.EmailVerificationResponse, error) {
	err := a.service.RequestEmailVerification(ctx, request.Email)
	if err != nil {
		return nil, err
	}
	return &identityv1.EmailVerificationResponse{
		Message: "Email verification token has been sent",
	}, nil
}

func (a *AuthGrpcController) VerifyEmail(
	ctx context.Context,
	request *identityv1.VerifyEmailRequest,
) (*identityv1.VerifyEmailResponse, error) {
	parsedUserId, err := uuid.Parse(request.UserId)
	if err != nil || parsedUserId == uuid.Nil() {
		return nil, app_error.BadRequest(errors.New("invalid user_id"), "invalid user_id")
	}
	user, err := a.service.VerifyEmail(ctx, parsedUserId, request.Token)
	if err != nil {
		return nil, err
	}
	return &identityv1.VerifyEmailResponse{
		User: toUser(user),
	}, nil
}

func (a *AuthGrpcController) LookupSession(
	ctx context.Context,
	request *identityv1.LookupSessionRequest,
) (*identityv1.LookupSessionResponse, error) {
	session, err := a.service.LookupSession(ctx, request.SessionToken)
	if err != nil {
		return nil, err
	}
	return &identityv1.LookupSessionResponse{
		Session: toSession(session),
	}, nil
}

func (a *AuthGrpcController) PasswordReset(
	ctx context.Context,
	request *identityv1.PasswordResetRequest,
) (*identityv1.PasswordResetResponse, error) {
	if err := a.service.RequestPasswordReset(ctx, request.Email); err != nil {
		return nil, err
	}
	return &identityv1.PasswordResetResponse{Message: "Reset password token has been sent to your email"}, nil
}

func (a *AuthGrpcController) ResetPassword(
	ctx context.Context,
	request *identityv1.ResetPasswordRequest,
) (*identityv1.ResetPasswordResponse, error) {
	if err := a.service.ResetPassword(ctx, request.Token, request.Email, request.NewPassword); err != nil {
		return nil, err
	}
	return &identityv1.ResetPasswordResponse{Message: "Password reset successfu, please login again"}, nil
}

func (a *AuthGrpcController) Logout(
	ctx context.Context,
	request *identityv1.LogoutRequest,
) (*identityv1.LogoutResponse, error) {
	if err := a.service.Logout(ctx, request.SessionToken); err != nil {
		return nil, err
	}
	return &identityv1.LogoutResponse{}, nil
}

func toUser(user *identity_domain.UserEntity) *identityv1.User {
	return &identityv1.User{
		Id:            user.ID.String(),
		Email:         user.Email,
		EmailVerified: user.VerifiedAt != nil,
		CreatedAt:     timestamppb.New(user.CreatedAt),
	}
}

func toSession(session *identity_domain.SessionEntity) *identityv1.Session {
	return &identityv1.Session{
		SessionToken: session.Token,
		ExpiresAt:    timestamppb.New(session.ExpiresAt),
		User:         toUser(&session.User),
	}
}
