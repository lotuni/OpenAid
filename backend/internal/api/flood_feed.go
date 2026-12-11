package api

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"time"
)

const jmaXMLRoot = "https://www.data.jma.go.jp/developer/xml/"

var floodBulletinFilename = regexp.MustCompile(`_VXKO[5-8][0-9]_.*\.xml$`)

type floodFeed struct {
	root   *url.URL
	client *http.Client
	seen   map[string]time.Time
}

// WatchFloods polls once at startup and then once per minute. The hourly
// feed provides catch-up after outages beyond the short feed's retention.
func (api *API) WatchFloods(ctx context.Context, directory string, logError func(error)) {
	root, _ := url.Parse(jmaXMLRoot)
	feed := floodFeed{
		root: root, seen: make(map[string]time.Time),
		client: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	gsi := newGSICatalog()
	var lastHistory, lastGSI time.Time
	for ctx.Err() == nil {
		withHistory := time.Since(lastHistory) >= time.Hour
		if withHistory {
			lastHistory = time.Now()
		}
		if err := feed.poll(ctx, api, withHistory); err != nil {
			logError(err)
		} else if time.Since(lastGSI) >= 10*time.Minute && api.hasPendingInundation() {
			lastGSI = time.Now()
			scan, cancel := context.WithTimeout(ctx, 30*time.Second)
			err := gsi.assessFloods(scan, api)
			cancel()
			if err != nil {
				logError(fmt.Errorf("GSI inundation: %w", err))
			}
		}
		if err := api.importFloodInundation(directory); err != nil {
			logError(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (feed *floodFeed) poll(ctx context.Context, api *API, withHistory bool) error {
	now := time.Now()
	for link, seenAt := range feed.seen {
		if now.Sub(seenAt) > 8*24*time.Hour {
			delete(feed.seen, link)
		}
	}
	files := []string{"feed/extra.xml"}
	if withHistory {
		files = append(files, "feed/extra_l.xml")
	}
	var reports []receivedFloodReport
	var errs []error
	visited := make(map[string]bool)
	for _, file := range files {
		links, err := feed.links(ctx, file)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, link := range links {
			if !feed.seen[link].IsZero() || visited[link] {
				continue
			}
			visited[link] = true
			data, err := getFloodResource(ctx, feed.client, link, 2<<20)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			report, err := decodeFloodBulletin(link, data)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			reports = append(reports, report)
		}
	}
	registered, err := api.registerFloodReports(reports)
	for _, link := range registered {
		feed.seen[link] = now
	}
	return errors.Join(append(errs, err)...)
}

func decodeFloodBulletin(link string, data []byte) (receivedFloodReport, error) {
	report := receivedFloodReport{link: link}
	if err := xml.Unmarshal(data, &report.jmaFloodReport); err != nil {
		return receivedFloodReport{}, fmt.Errorf("decode bulletin %s: %w", link, err)
	}
	return report, nil
}

func (api *API) registerFloodReports(reports []receivedFloodReport) ([]string, error) {
	slices.SortFunc(reports, func(a, b receivedFloodReport) int {
		return a.IssuedAt.Compare(b.IssuedAt)
	})
	var registered []string
	var errs []error
	for _, report := range reports {
		if err := api.registerFloodReport(report); err != nil {
			errs = append(errs, fmt.Errorf("register bulletin %s: %w", report.link, err))
			continue
		}
		registered = append(registered, report.link)
	}
	return registered, errors.Join(errs...)
}

func (feed *floodFeed) links(ctx context.Context, file string) ([]string, error) {
	data, err := getFloodResource(ctx, feed.client, feed.root.JoinPath(file).String(), 16<<20)
	if err != nil {
		return nil, err
	}
	var atom struct {
		XMLName xml.Name `xml:"http://www.w3.org/2005/Atom feed"`
		Entries []struct {
			Links []struct {
				Href string `xml:"href,attr"`
			} `xml:"link"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal(data, &atom); err != nil {
		return nil, fmt.Errorf("decode JMA Atom feed %s: %w", file, err)
	}
	var links []string
	for _, entry := range atom.Entries {
		for _, link := range entry.Links {
			target, err := feed.root.Parse(link.Href)
			if err != nil || target.Scheme != feed.root.Scheme || target.Host != feed.root.Host ||
				target.User != nil || target.RawQuery != "" || target.Fragment != "" ||
				path.Dir(target.Path) != feed.root.JoinPath("data").Path ||
				!floodBulletinFilename.MatchString(path.Base(target.Path)) {
				continue
			}
			links = append(links, target.String())
		}
	}
	return links, nil
}

func getFloodResource(ctx context.Context, client *http.Client, endpoint string, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", endpoint, response.Status)
	}
	data, err := readFloodData(response.Body, limit)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", endpoint, err)
	}
	return data, nil
}

func readFloodData(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = errors.New("flood data exceeds size limit")
	}
	return data, err
}
