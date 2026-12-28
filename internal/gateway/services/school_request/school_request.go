package schoolrequest

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"time"

	identityv1 "github.com/callmhejerry/go-sms/gen/go_sms/identity/v1"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	"github.com/callmhejerry/go-sms/internal/gateway/middleware"
	schoolrequestdto "github.com/callmhejerry/go-sms/internal/gateway/services/school_request/school_request_dto"
	upload_service "github.com/callmhejerry/go-sms/internal/gateway/services/upload/service"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
	"github.com/callmhejerry/go-sms/internal/platform/httpx"
)

type SchoolRequestHandler struct {
	client        identityv1connect.SchoolServiceClient
	uploadService *upload_service.UploadService
}

func NewSchoolRequestHandler(
	client identityv1connect.SchoolServiceClient,
	uploadService *upload_service.UploadService,
) *SchoolRequestHandler {
	return &SchoolRequestHandler{
		client:        client,
		uploadService: uploadService,
	}
}

func (s *SchoolRequestHandler) Mount(api *http.ServeMux) {
	schoolRequestV1 := http.NewServeMux()
	api.Handle("/v1/school/", http.StripPrefix("/v1/school", schoolRequestV1))

	schoolRequestV1.HandleFunc("POST /request", s.CreateSchoolRequest)
	schoolRequestV1.HandleFunc("POST /request/{id}/submit", s.SubmitSchoolRequest)
	schoolRequestV1.HandleFunc("POST /request/{id}/documents", s.UploadSchoolDocument)
}

func (s *SchoolRequestHandler) CreateSchoolRequest(
	w http.ResponseWriter,
	r *http.Request,
) {
	user := middleware.UserFromCtx(r.Context())
	if user == nil {
		httpx.RespondWithError(w, r, app_error.Unauthorized())
		return
	}

	var request schoolrequestdto.CreateSchoolRequest
	if err := httpx.DecodeRequestBody(w, r, &request); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}

	response, err := s.client.CreateSchool(r.Context(), &identityv1.CreateSchoolRequest{
		Slug:        request.Slug,
		DisplayName: request.DisplayName,
		LegalName:   request.LegalName,
		UserId:      user.ID.String(),
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}

	httpx.Respond(w, http.StatusOK, schoolrequestdto.SchoolRequestResponse{
		ID:          response.School.Id,
		Slug:        response.School.GetSlug(),
		DisplayName: response.School.GetDisplayName(),
		LegalName:   response.School.GetLegalName(),
		Status:      response.School.GetStatus(),
		CreatedAt:   response.School.GetCreatedAt().AsTime().Format(time.RFC3339),
	})
}

func (s *SchoolRequestHandler) SubmitSchoolRequest(
	w http.ResponseWriter,
	r *http.Request,
) {
	user := middleware.UserFromCtx(r.Context())
	if user == nil {
		return
	}
	requestID := r.PathValue("id")
	if requestID == "" {
		errMsg := "request id is missing"
		httpx.RespondWithError(w, r, app_error.BadRequest(errors.New(errMsg), errMsg))
		return
	}

	response, err := s.client.SubmitSchoolRequest(r.Context(), &identityv1.SubmitSchoolRequestRequest{
		RequestId: requestID,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}

	httpx.Respond(w, http.StatusOK, schoolrequestdto.SchoolRequestResponse{
		ID:          response.School.Id,
		Slug:        response.School.GetSlug(),
		DisplayName: response.School.GetDisplayName(),
		LegalName:   response.School.GetLegalName(),
		Status:      response.School.GetStatus(),
		CreatedAt:   response.School.GetCreatedAt().AsTime().Format(time.RFC3339),
	})
}

func (s *SchoolRequestHandler) UploadSchoolDocument(
	w http.ResponseWriter, r *http.Request,
) {
	user := middleware.UserFromCtx(r.Context())
	if user == nil {
		httpx.RespondWithError(w, r, app_error.Unauthorized())
		return
	}

	requestID := r.PathValue("id")
	if requestID == "" {
		errMsg := "request id is missing"
		httpx.RespondWithError(w, r, app_error.BadRequest(errors.New(errMsg), errMsg))
		return
	}

	buf := make([]byte, 32)
	rand.Read(buf)
	fileName := base64.RawURLEncoding.EncodeToString(buf)
	storageKey := fmt.Sprintf("school/%s/%s", requestID, fileName)

	result, err := s.uploadService.UploadFile(r, 2<<20, []string{"jpeg", "pdf", "jpg", "png"}, storageKey)
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	docType := r.FormValue("type")

	_, err = s.client.UploadSchoolDocument(r.Context(), &identityv1.UploadSchoolDocumentRequest{
		Type:            docType,
		StorageKey:      result.StorageKey,
		RequestId:       requestID,
		UserId:          user.ID.String(),
		StorageProvider: result.StorageProvider,
		FileName:        result.FileName,
		SizeBytes:       result.FileSize,
		ContentType:     result.FileExt,
	})

	if err != nil {
		// TODO: IF THIS FAILS , PUT IT IN A QUEUE FOR RETRY
		s.uploadService.DeleteFile(r.Context(), result.StorageKey, result.FileExt)
		httpx.RespondWithError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]string{})
}
