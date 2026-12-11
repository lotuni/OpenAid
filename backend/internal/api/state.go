package api

import (
	"bytes"
	"encoding/json"
	"maps"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/statefile"
)

type snapshot struct {
	Version     int
	Mode        string
	Allocations []*allocation
	Disasters   map[string]disaster
	Projects    map[string]project
	Donations   map[string]donation
	Assessments map[string]map[string]assessment
	FloodAreas  map[string]floodWatch `json:",omitempty"`
}

const statusOnlySnapshot = 1

// operationStatuses reads both the current status strings and legacy result
// objects. Legacy transaction details are discarded during decoding.
type operationStatuses map[settlement.Operation]settlement.Status

func (statuses *operationStatuses) UnmarshalJSON(data []byte) error {
	var raw map[settlement.Operation]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	result := make(operationStatuses, len(raw))
	for operation, value := range raw {
		var status settlement.Status
		if err := json.Unmarshal(value, &status); err != nil {
			var legacy struct{ Status settlement.Status }
			if err := json.Unmarshal(value, &legacy); err != nil {
				return err
			}
			status = legacy.Status
		}
		result[operation] = status
	}
	*statuses = result
	return nil
}

func NewDemo(now func() time.Time, path string) (*API, error) {
	mockPath := ""
	if path != "" {
		mockPath = path + ".settlement"
	}
	mock, err := settlement.NewPersistentMock(now, mockPath)
	if err != nil {
		return nil, err
	}
	api, err := newAPI(now, mock, path)
	if err != nil {
		return nil, err
	}
	api.demo = mock
	if err := api.configureMode("mock"); err != nil {
		return nil, err
	}
	return api, nil
}

func newAPI(now func() time.Time, service settlement.Service, path string) (*API, error) {
	api := &API{
		now: now, service: service, path: path, sources: maps.Clone(demoDonors),
		data: snapshot{
			Disasters: map[string]disaster{}, Projects: map[string]project{},
			Donations: map[string]donation{}, Assessments: map[string]map[string]assessment{},
		},
		residents: map[string]resident{
			"resident-a": {
				ID: "resident-a", Address: "埼玉県・架空住宅A", Wallet: "demo-resident-a",
				Latitude: 35.944014, Longitude: 139.521265, Age: 42, Sex: "female",
			},
			"resident-b": {
				ID: "resident-b", Address: "埼玉県・架空住宅B", Wallet: "demo-resident-b",
				Latitude: 35.944014, Longitude: 139.522765, Age: 45, Sex: "male",
			},
		},
	}
	if err := statefile.Load(path, &api.data); err != nil {
		return nil, err
	}
	return api, nil
}

// change commits related state together. Callers hold api.mu.
func (api *API) change(update func()) error {
	before, err := json.Marshal(api.data)
	if err != nil {
		return err
	}
	update()
	api.data.Version = statusOnlySnapshot
	after, err := json.Marshal(api.data)
	if err == nil && bytes.Equal(before, after) {
		return nil
	}
	if err == nil {
		err = statefile.Save(api.path, json.RawMessage(after))
	}
	if err != nil {
		// The previous snapshot was serialized successfully above.
		var restored snapshot
		if restoreErr := json.Unmarshal(before, &restored); restoreErr != nil {
			panic(restoreErr)
		}
		api.data = restored
		return err
	}
	return nil
}
