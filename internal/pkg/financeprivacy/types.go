package financeprivacy

type Preferences struct {
	OriginalImageRetention string `json:"originalImageRetention"`
	AnalyticsConsent       bool   `json:"analyticsConsent"`
}

type UpdateRequest struct {
	OriginalImageRetention *string `json:"originalImageRetention,omitempty"`
	AnalyticsConsent       *bool   `json:"analyticsConsent,omitempty"`
}

type PrivacyPreferences = Preferences
type PrivacyPreferencesRequest = UpdateRequest
