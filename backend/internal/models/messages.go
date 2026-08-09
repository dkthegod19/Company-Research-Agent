package models

// MessageRequest is the payload for POST /messages.
type MessageRequest struct {
	Company string `json:"company"`
	Role    string `json:"role"`
	Resume  string `json:"resume"`
	// Context is free-form extra detail, e.g. "referred by Jane Doe",
	// "interviewer's name is John", "applying for the new payments team".
	Context string `json:"context"`
}

// MessageSet is the set of outreach messages generated for a role.
type MessageSet struct {
	ColdEmail       string `json:"coldEmail"`
	LinkedInMessage string `json:"linkedInMessage"`
	ReferralRequest string `json:"referralRequest"`
	FollowUp        string `json:"followUp"`
	ThankYouNote    string `json:"thankYouNote"`
}
