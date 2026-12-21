package identity_controller

import (
	"context"

	identityv1 "github.com/callmhejerry/go-sms/gen/go_sms/identity/v1"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	identity_service "github.com/callmhejerry/go-sms/internal/identity/services"
)

type SchoolRequestGrpcController struct {
	schoolRequestService *identity_service.SchoolRequestService
}

func NewSchoolRequestGrpcController(schoolRequestService *identity_service.SchoolRequestService) identityv1connect.SchoolServiceHandler {
	return &SchoolRequestGrpcController{
		schoolRequestService: schoolRequestService,
	}
}

func (c *SchoolRequestGrpcController) CreateSchool(context.Context, *identityv1.CreateSchoolRequest) (*identityv1.CreateSchoolResponse, error) {
	return nil, nil
}
