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

type SchoolRequestGrpcController struct {
	schoolRequestService *identity_service.SchoolRequestService
}

func NewSchoolRequestGrpcController(schoolRequestService *identity_service.SchoolRequestService) identityv1connect.SchoolServiceHandler {
	return &SchoolRequestGrpcController{
		schoolRequestService: schoolRequestService,
	}
}

func (c *SchoolRequestGrpcController) CreateSchool(
	ctx context.Context,
	request *identityv1.CreateSchoolRequest,
) (*identityv1.CreateSchoolResponse, error) {
	parsedUserId, err := uuid.Parse(request.GetUserId())
	if err != nil || parsedUserId == uuid.Nil() {
		return nil, app_error.BadRequest(errors.New("invalid user_id"), "invalid user_id")
	}
	response, err := c.schoolRequestService.CreateSchoolRequest(
		ctx,
		parsedUserId,
		request.GetDisplayName(),
		request.GetLegalName(),
		request.GetSlug(),
	)
	if err != nil {
		return nil, err
	}
	return &identityv1.CreateSchoolResponse{
		School: &identityv1.School{
			Id:          response.ID.String(),
			DisplayName: response.DisplayName,
			LegalName:   response.LegalName,
			Slug:        response.Slug,
			CreatedAt:   timestamppb.New(response.CreatedAt),
			Status:      string(response.Status),
		},
	}, nil
}

func (c *SchoolRequestGrpcController) SubmitSchoolRequest(
	ctx context.Context,
	request *identityv1.SubmitSchoolRequestRequest,
) (*identityv1.SubmitSchoolRequestResponse, error) {
	requestID, err := uuid.Parse(request.RequestId)
	if err != nil {
		return nil, app_error.BadRequest(errors.New("invalid request_id"), "invalid request_id")
	}
	response, err := c.schoolRequestService.SubmitSchoolRequest(ctx, requestID)
	if err != nil {
		return nil, err
	}
	return &identityv1.SubmitSchoolRequestResponse{
		School: &identityv1.School{
			Id:          response.ID.String(),
			DisplayName: response.DisplayName,
			LegalName:   response.LegalName,
			Slug:        response.Slug,
			CreatedAt:   timestamppb.New(response.CreatedAt),
			Status:      string(response.Status),
		},
	}, nil
}

func (c *SchoolRequestGrpcController) UploadSchoolDocument(
	ctx context.Context,
	request *identityv1.UploadSchoolDocumentRequest,
) (*identityv1.UploadSchoolDocumentResponse, error) {
	requestID, err := uuid.Parse(request.RequestId)
	if err != nil {
		return nil, app_error.BadRequest(errors.New("invalid request_id"), "invalid request_id")
	}

	userID, err := uuid.Parse(request.UserId)
	if err != nil {
		return nil, app_error.BadRequest(errors.New("invalid user_id"), "invalid user_id")
	}

	err = c.schoolRequestService.UploadSchoolRequestDocument(ctx, requestID, userID, request.StorageProvider, identity_domain.SchoolRequestDocumentEntity{
		Type:        identity_domain.SchoolRequestDocumentType(request.Type),
		FileName:    request.FileName,
		StorageKey:  request.StorageKey,
		FileSize:    request.SizeBytes,
		ContentType: request.ContentType,
	})
	return nil, nil
}
