package financecapability

import "context"

const maxUploadBytes int64 = 10 << 20

type Service interface {
	Get(ctx context.Context) (*Response, error)
}

type service struct {
	availability Availability
}

type Availability struct {
	Recognition bool
	ImportCSV   bool
	ImportXLSX  bool
	ImportPDF   bool
	Rules       bool
	Recurring   bool
	Timeline    bool
	Privacy     bool
	DataExport  bool
}

func NewService(availability Availability) Service {
	return &service{availability: availability}
}

func (s *service) Get(context.Context) (*Response, error) {
	return &Response{
		Recognition: RecognitionCapability{Enabled: s.availability.Recognition, MaxUploadBytes: maxUploadBytes},
		Import: ImportCapability{
			CSV:  s.availability.ImportCSV,
			XLSX: s.availability.ImportXLSX,
			PDF:  s.availability.ImportPDF,
		},
		Rules:      s.availability.Rules,
		Recurring:  s.availability.Recurring,
		Timeline:   s.availability.Timeline,
		Privacy:    s.availability.Privacy,
		DataExport: s.availability.DataExport,
	}, nil
}
