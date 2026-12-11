package residents

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestResolvePostalCode(t *testing.T) {
	profiles, err := ReadProfiles(strings.NewReader(`[{"id":"resident-a","postal_code":"012-3456","wallet":"demo-resident-a","age":42,"sex":"female"}]`))
	if err != nil {
		t.Fatal(err)
	}
	profiles = append(profiles, profiles[0])
	const location = `{"prefecture":"県","city":"市","town":"中央","postal":"0123456","x":"140.25","y":"36.5"}`
	for _, tc := range []struct {
		name  string
		body  string
		valid bool
	}{
		{"location", `{"response":{"location":[` + location + `,` + location + `]}}`, true},
		{"ambiguous", `{"response":{"location":[` + location + `,` + strings.Replace(location, "中央", "北町", 1) + `]}}`, false},
		{"unknown", `{"response":{"error":"no result"}}`, false},
		{"invalid point", `{"response":{"location":[` + strings.Replace(location, "36.5", "91", 1) + `]}}`, false},
		{"wrong postal code", `{"response":{"location":[` + strings.Replace(location, "0123456", "0123457", 1) + `]}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				query := req.URL.Query()
				if req.Method != http.MethodGet || req.URL.Host != "geoapi.heartrails.com" ||
					query.Get("method") != "searchByPostal" || query.Get("postal") != "0123456" || len(query) != 2 {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			areas, err := Resolve(context.Background(), client, profiles)
			if !tc.valid {
				if err == nil {
					t.Fatal("expected lookup to fail")
				}
				return
			}
			area := areas["0123456"]
			if err != nil || calls != 1 || area.Address != "県市中央" || len(area.Points) != 1 ||
				area.Points[0] != (Point{Latitude: 36.5, Longitude: 140.25}) {
				t.Fatalf("Resolve = %+v, %v, %d calls", areas, err, calls)
			}
		})
	}
}

func TestReadProfilesHomeCoordinates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		home  string
		valid bool
	}{
		{"missing home", "", true},
		{"valid", `,"home":{"latitude":35,"longitude":139}`, true},
		{"missing longitude", `,"home":{"latitude":35}`, false},
		{"out of range", `,"home":{"latitude":91,"longitude":139}`, false},
		{"unexpected field", `,"home":{"latitude":35,"longitude":139,"accuracy":5}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const profile = `[{"id":"resident-a","postal_code":"3500844","wallet":"demo-resident-a","age":42,"sex":"female"`
			profiles, err := ReadProfiles(strings.NewReader(profile + tc.home + `}]`))
			if (err == nil) != tc.valid {
				t.Fatalf("ReadProfiles returned %v, want valid=%v", err, tc.valid)
			}
			if tc.valid && (profiles[0].Home != nil) != (tc.home != "") {
				t.Fatalf("unexpected stored home: %+v", profiles[0].Home)
			}
		})
	}
}
