package schoolrequestdto

type CreateSchoolRequest struct {
	Slug        string `json:"slug"`
	LegalName   string `json:"legal_name"`
	DisplayName string `json:"display_name"`
}

type SchoolRequestDocuments struct {
	Documents []document `json:"documents"`
}

type document struct {
	Type string `json:"type"`
	Url  string `json:"url"`
}
