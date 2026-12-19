package identity_controller

import (
	"context"

	identityv1 "github.com/callmhejerry/go-sms/gen/go_sms/identity/v1"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	identity_service "github.com/callmhejerry/go-sms/internal/identity/services"
)

type IdentityGrpcController struct {
	service *identity_service.IdentityService
}

func NewGrpcController(service *identity_service.IdentityService) identityv1connect.SchoolServiceHandler {
	return &IdentityGrpcController{
		service: service,
	}
}

func (c *IdentityGrpcController) CreateSchool(context.Context, *identityv1.CreateSchoolRequest) (*identityv1.CreateSchoolResponse, error) {
	return nil, nil
}
func (c *IdentityGrpcController) CreateSchoolBranch(context.Context, *identityv1.CreateSchoolBranchRequest) (*identityv1.CreateSchoolBranchResponse, error) {
	return nil, nil
}
