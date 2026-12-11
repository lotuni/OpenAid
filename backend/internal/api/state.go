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
				ID: "resident-a", Address: "荒川区南千住・架空住宅A", Wallet: "demo-resident-a",
				Latitude: 35.738, Longitude: 139.799, Age: 42, Sex: "female",
			},
			"resident-b": {
				ID: "resident-b", Address: "荒川区南千住・架空住宅B", Wallet: "demo-resident-b",
				Latitude: 35.735, Longitude: 139.795, Age: 45, Sex: "male",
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
