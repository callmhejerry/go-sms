package schoolrequestdto

type SchoolRequestResponse struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	DisplayName string `json:"display_name"`
	LegalName   string `json:"legal_name"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}
