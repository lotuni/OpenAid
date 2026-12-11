package residents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const postalEndpoint = "https://geoapi.heartrails.com/api/json"

var postalCode = regexp.MustCompile(`^[0-9]{3}-?[0-9]{4}$`)
var residentID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

type postalResponse struct {
	Response struct {
		Error     string `json:"error"`
		Locations []struct {
			Prefecture string `json:"prefecture"`
			City       string `json:"city"`
			Town       string `json:"town"`
			Postal     string `json:"postal"`
			Longitude  string `json:"x"`
			Latitude   string `json:"y"`
		} `json:"location"`
	} `json:"response"`
}

func (p Point) valid() bool {
	return p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180 &&
		(p.Latitude != 0 || p.Longitude != 0)
}

func (p *Point) UnmarshalJSON(data []byte) error {
	var input struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return err
	}
	if input.Latitude == nil || input.Longitude == nil {
		return errors.New("home requires latitude and longitude")
	}
	point := Point{Latitude: *input.Latitude, Longitude: *input.Longitude}
	if !point.valid() {
		return errors.New("home coordinates are invalid")
	}
	*p = point
	return nil
}

func ReadProfiles(input io.Reader) ([]Profile, error) {
	var profiles []Profile
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&profiles); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, errors.New("expected one JSON array of residents")
	}
	if len(profiles) == 0 {
		return nil, errors.New("resident input is empty")
	}
	seen := make(map[string]bool, len(profiles))
	for i := range profiles {
		p := &profiles[i]
		if !residentID.MatchString(p.ID) || seen[p.ID] || !postalCode.MatchString(p.PostalCode) ||
			strings.TrimSpace(p.Wallet) == "" || p.Age < 0 || p.Age > 150 ||
			(p.Sex != "female" && p.Sex != "male" && p.Sex != "unknown") || p.Address != "" {
			return nil, fmt.Errorf("invalid or duplicate resident at row %d", i+1)
		}
		p.PostalCode = strings.ReplaceAll(p.PostalCode, "-", "")
		seen[p.ID] = true
	}
	return profiles, nil
}

func Resolve(ctx context.Context, client *http.Client, profiles []Profile) (map[string]Area, error) {
	areas := make(map[string]Area)
	for _, profile := range profiles {
		code := profile.PostalCode
		if _, ok := areas[code]; ok {
			continue
		}
		area, err := resolvePostalCode(ctx, client, code)
		if err != nil {
			return nil, fmt.Errorf("postal code %s: %w", code, err)
		}
		areas[code] = area
	}
	return areas, nil
}

func resolvePostalCode(ctx context.Context, client *http.Client, code string) (Area, error) {
	query := url.Values{"method": {"searchByPostal"}, "postal": {code}}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, postalEndpoint+"?"+query.Encode(), nil)
	if err != nil {
		return Area{}, err
	}
	response, err := client.Do(request)
	if err != nil {
		return Area{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Area{}, fmt.Errorf("HeartRails Geo API returned HTTP %d", response.StatusCode)
	}
	const maxResponse = 1 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
	if err != nil {
		return Area{}, err
	}
	if len(data) > maxResponse {
		return Area{}, errors.New("HeartRails Geo API response exceeds 1 MiB")
	}
	var result postalResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return Area{}, fmt.Errorf("read HeartRails Geo API response: %w", err)
	}
	if result.Response.Error != "" || len(result.Response.Locations) == 0 {
		return Area{}, errors.New("HeartRails Geo API returned no postal locations")
	}
	var area Area
	seen := map[Point]bool{}
	for _, location := range result.Response.Locations {
		lat, latErr := strconv.ParseFloat(location.Latitude, 64)
		lon, lonErr := strconv.ParseFloat(location.Longitude, 64)
		point := Point{Latitude: lat, Longitude: lon}
		if location.Postal != code || location.Prefecture == "" || location.City == "" ||
			location.Town == "" || strings.Contains(location.Town, "以下に掲載がない場合") ||
			latErr != nil || lonErr != nil || !point.valid() {
			return Area{}, errors.New("HeartRails Geo API returned an invalid postal location")
		}
		address := location.Prefecture + location.City + location.Town
		if area.Address != "" && area.Address != address {
			return Area{}, errors.New("postal code maps to multiple towns")
		}
		area.Address = address
		if !seen[point] {
			area.Points = append(area.Points, point)
			seen[point] = true
		}
	}
	return area, nil
}
