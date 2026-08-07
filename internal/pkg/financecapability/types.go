package financecapability

type RecognitionCapability struct {
	Enabled        bool  `json:"enabled"`
	MaxUploadBytes int64 `json:"maxUploadBytes"`
}

type ImportCapability struct {
	CSV  bool `json:"csv"`
	XLSX bool `json:"xlsx"`
	PDF  bool `json:"pdf"`
}

type Response struct {
	Recognition RecognitionCapability `json:"recognition"`
	Import      ImportCapability      `json:"import"`
	Rules       bool                  `json:"rules"`
	Recurring   bool                  `json:"recurring"`
	Timeline    bool                  `json:"timeline"`
	Privacy     bool                  `json:"privacy"`
	DataExport  bool                  `json:"dataExport"`
	Pro         bool                  `json:"pro"`
}
