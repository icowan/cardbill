package financecapability

type RecognitionCapability struct {
	Enabled             bool     `json:"enabled"`
	MaxUploadBytes      int64    `json:"maxUploadBytes"`
	SchemaVersion       int      `json:"schemaVersion"`
	SupportedKinds      []string `json:"supportedKinds"`
	JobInbox            bool     `json:"jobInbox,omitempty"`
	ReferenceMatching   bool     `json:"referenceMatching,omitempty"`
	CategorySuggestions bool     `json:"categorySuggestions,omitempty"`
}

type ImportCapability struct {
	CSV  bool `json:"csv"`
	XLSX bool `json:"xlsx"`
	PDF  bool `json:"pdf"`
}

type Response struct {
	PaymentSourceSelection bool                  `json:"paymentSourceSelection"`
	RepaymentReversal      bool                  `json:"repaymentReversal"`
	LedgerSummary          bool                  `json:"ledgerSummary"`
	Recognition            RecognitionCapability `json:"recognition"`
	Import                 ImportCapability      `json:"import"`
	Rules                  bool                  `json:"rules"`
	Recurring              bool                  `json:"recurring"`
	Timeline               bool                  `json:"timeline"`
	Privacy                bool                  `json:"privacy"`
	DataExport             bool                  `json:"dataExport"`
	Pro                    bool                  `json:"pro"`
}
