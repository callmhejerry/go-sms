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

func (c *SchoolRequestGrpcController) SubmitSchoolDocument(
	ctx context.Context,
	request *identityv1.SubmitSchoolDocumentRequest,
) (*identityv1.SubmitSchoolDocumentResponse, error) {
	parsedRequestID, err := uuid.Parse(request.RequestId)
	if err != nil || parsedRequestID == uuid.Nil() {
		return nil, app_error.BadRequest(errors.New("invalid request_id"), "invalid request_id")
	}
	documents := make([]identity_domain.SchoolRequestDocumentEntity, 0, len(request.Documents))

	for _, doc := range request.Documents {
		documents = append(documents, identity_domain.SchoolRequestDocumentEntity{
			Type: identity_domain.SchoolRequestDocumentType(doc.GetType()),
			Url:  doc.GetUrl(),
		})
	}
	err = c.schoolRequestService.SubmitSchoolRequestDocument(ctx, parsedRequestID, documents)
	if err != nil {
		return nil, err
	}
	return &identityv1.SubmitSchoolDocumentResponse{}, nil
}
