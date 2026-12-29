package financenotification

type TemplateState struct {
	TemplateID            string `json:"templateId"`
	Mode                  string `json:"mode"`
	State                 string `json:"state"`
	AvailableGrants       int    `json:"availableGrants"`
	RequiresAuthorization bool   `json:"requiresAuthorization"`
}

type PreferencesResponse struct {
	WeeklyReportReminder bool                     `json:"weeklyReportReminder"`
	CardDueReminder      bool                     `json:"cardDueReminder"`
	Templates            map[string]TemplateState `json:"templates"`
}

type PreferencesRequest struct {
	WeeklyReportReminder *bool `json:"weeklyReportReminder"`
	CardDueReminder      *bool `json:"cardDueReminder"`
}

type AuthorizeRequest struct {
	Code      string            `json:"code"`
	Decisions map[string]string `json:"decisions"`
}

type AuthorizationResponse struct {
	Templates []TemplateState `json:"templates"`
}
