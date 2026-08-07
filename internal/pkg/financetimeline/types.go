package financetimeline

type EventResponse struct {
	ID        string `json:"id"`
	SourceID  string `json:"sourceId"`
	Type      string `json:"type"`
	Kind      string `json:"kind,omitempty"`
	Title     string `json:"title"`
	Status    string `json:"status,omitempty"`
	Period    string `json:"period,omitempty"`
	AmountFen int64  `json:"amountFen"`
	EventAt   string `json:"eventAt"`
	LocalDate string `json:"localDate"`
	Actual    bool   `json:"actual"`
	Scheduled bool   `json:"scheduled"`
}

type CalendarResponse struct {
	Month    string          `json:"month"`
	Timezone string          `json:"timezone"`
	Items    []EventResponse `json:"items"`
}

type TimelineResponse struct {
	From     string          `json:"from"`
	To       string          `json:"to"`
	Timezone string          `json:"timezone"`
	Items    []EventResponse `json:"items"`
}
