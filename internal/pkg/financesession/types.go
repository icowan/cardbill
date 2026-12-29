package financesession

type LoginRequest struct {
	Code           string         `json:"code"`
	DisplayName    string         `json:"displayName"`
	PrivacyConsent PrivacyConsent `json:"privacyConsent"`
}
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}
type LogoutRequest struct {
	FamilyID string `json:"familyId"`
}
type ProfileRequest struct {
	DisplayName string `json:"displayName"`
}
type PrivacyConsent struct {
	Accepted      bool   `json:"accepted"`
	PolicyVersion string `json:"policyVersion"`
}
type SessionResponse struct {
	AccountID              string `json:"accountId"`
	DisplayName            string `json:"displayName"`
	Status                 string `json:"status"`
	PrivacyConsentRequired bool   `json:"privacyConsentRequired"`
	PrivacyPolicyVersion   string `json:"privacyPolicyVersion"`
	AccessToken            string `json:"accessToken,omitempty"`
	RefreshToken           string `json:"refreshToken,omitempty"`
	RefreshFamilyID        string `json:"refreshFamilyId,omitempty"`
}
