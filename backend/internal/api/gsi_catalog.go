package api

import (
	"bytes"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

var japanTime = time.FixedZone("JST", 9*60*60)

var (
	gsiYear            = regexp.MustCompile(`(20[0-9]{2})年|令和(元|[0-9]{1,2})年`)
	gsiObservationTime = regexp.MustCompile(`(?:20[0-9]{2}年|令和(?:元|[0-9]{1,2})年(?:\(20[0-9]{2}年\))?)?([0-9]{1,2})月([0-9]{1,2})日([0-9]{1,2})時(?:([0-9]{1,2})分)?(?:時点|頃?に撮影)`)
	gsiFloodSection    = regexp.MustCompile(`^(?:[0-9]+[.．]?)?浸水推定図(?:\(速報\))?$`)
	gsiFloodCaption    = regexp.MustCompile(`浸水推定図(?:\(([^)]+)\)|「([^」]+)」)`)
)

type gsiMap struct {
	page, download string
	rivers         []string
	prefecture     string
	arakawaBasin   bool
	year           int
	observedAt     time.Time
	archiveMember  string
	archiveSHA256  string
	historical     *gsiHistoricalEvidence
}

func normalizeGSILabel(s string) string {
	return strings.Join(strings.Fields(norm.NFKC.String(s)), "")
}

func yearInGSILabel(s string) int {
	var year int
	for _, m := range gsiYear.FindAllStringSubmatch(s, -1) {
		var next int
		switch {
		case m[1] != "":
			next, _ = strconv.Atoi(m[1])
		case m[2] == "元":
			next = 2019
		default:
			era, _ := strconv.Atoi(m[2])
			next = 2018 + era
		}
		if year != 0 && year != next {
			return 0
		}
		year = next
	}
	return year
}

func gsiObservedAt(label string, pageYear int) time.Time {
	matches := gsiObservationTime.FindAllStringSubmatch(label, 2)
	if len(matches) != 1 {
		return time.Time{}
	}
	m := matches[0]
	year := yearInGSILabel(m[0])
	if year == 0 {
		if gsiYear.MatchString(m[0]) {
			return time.Time{}
		}
		year = pageYear
	}
	month, _ := strconv.Atoi(m[1])
	day, _ := strconv.Atoi(m[2])
	hour, _ := strconv.Atoi(m[3])
	minute, _ := strconv.Atoi(m[4])
	if year == 0 || hour > 23 || minute > 59 {
		return time.Time{}
	}
	at := time.Date(year, time.Month(month), day, hour, minute, 0, 0, japanTime)
	if at.Month() != time.Month(month) || at.Day() != day {
		return time.Time{}
	}
	return at
}

func gsiCaption(label string, year int) gsiMap {
	m := gsiFloodCaption.FindStringSubmatch(label)
	result := gsiMap{year: year, observedAt: gsiObservedAt(label, year)}
	if m == nil {
		return result
	}
	scope := m[1] + m[2]
	for _, prefecture := range []string{"埼玉県", "東京都"} {
		if strings.HasPrefix(scope, prefecture) {
			result.prefecture = prefecture
			scope = strings.TrimPrefix(scope, prefecture)
			break
		}
	}
	result.arakawaBasin = strings.HasPrefix(scope, "荒川水系")
	scope = strings.TrimPrefix(scope, "荒川水系")
	scope = strings.Trim(scope, "()")
	if scope != "" {
		result.rivers = strings.Split(scope, "・")
	}
	return result
}

func gsiDisasterPages(data []byte, index *url.URL, years map[int]bool) ([]*url.URL, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var pages []*url.URL
	seen := make(map[string]bool)
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" {
			continue
		}
		label := htmlLabel(n)
		if !years[yearInGSILabel(label)] ||
			(!strings.Contains(label, "台風") && !strings.Contains(label, "大雨") &&
				!strings.Contains(label, "豪雨") && !strings.Contains(label, "洪水")) {
			continue
		}
		link := gsiLink(index, n)
		if link == nil || !strings.HasPrefix(strings.ToUpper(link.Path), "/BOUSAI/") ||
			path.Ext(link.Path) != ".html" || seen[link.String()] {
			continue
		}
		seen[link.String()] = true
		pages = append(pages, link)
	}
	return pages, nil
}

func gsiPageMaps(data []byte, page *url.URL) ([]gsiMap, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var year int
	for node := range doc.Descendants() {
		if node.Type == html.ElementNode && node.Data == "h1" {
			year = yearInGSILabel(htmlLabel(node))
			break
		}
	}
	if year == 0 {
		return nil, nil
	}

	var maps []gsiMap
	var line strings.Builder
	var caption gsiMap
	var inFloodSection bool
	var sectionStart, sectionDates int
	var sectionObservation time.Time
	closeSection := func() {
		// Some single-map pages give the image acquisition time in their
		// opening description, outside the map caption.
		if inFloodSection && sectionDates == 1 && len(maps) == sectionStart+1 && maps[sectionStart].observedAt.IsZero() {
			maps[sectionStart].observedAt = sectionObservation
		}
	}
	flush := func() {
		label := normalizeGSILabel(line.String())
		line.Reset()
		switch {
		case strings.Contains(label, "浸水推定図"):
			caption = gsiCaption(label, year)
		case strings.HasPrefix(label, "この地図は") && len(maps) == sectionStart && len(caption.rivers) == 0:
			if observation := gsiObservedAt(label, year); !observation.IsZero() {
				sectionObservation = observation
				sectionDates++
			}
		case label != "" && !strings.HasPrefix(label, "(PDF") && !strings.HasPrefix(label, "(ZIP"):
			caption = gsiMap{}
		}
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode && inFloodSection {
			line.WriteString(n.Data)
			return
		}
		switch n.Data {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			flush()
			label := htmlLabel(n)
			if inFloodSection && gsiFloodCaption.MatchString(label) {
				caption = gsiCaption(label, year)
				return
			}
			closeSection()
			inFloodSection = gsiFloodSection.MatchString(label)
			sectionStart = len(maps)
			sectionDates = 0
			sectionObservation = time.Time{}
			caption = gsiCaption(label, year)
			return
		case "a":
			if inFloodSection {
				flush()
				label := htmlLabel(n)
				link := gsiLink(page, n)
				if link != nil && strings.Contains(label, "浸水") && strings.Contains(label, "輪郭線") &&
					strings.Contains(strings.ToLower(label), "geojson") {
					switch strings.ToLower(path.Ext(link.Path)) {
					case ".geojson", ".zip":
						resource := caption
						resource.page, resource.download, resource.year = page.String(), link.String(), year
						maps = append(maps, resource)
					}
				}
			}
			return
		case "script", "style", "template":
			return
		case "br", "div", "p", "li", "tr", "figure", "figcaption":
			flush()
			defer flush()
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	closeSection()
	return maps, nil
}

func htmlLabel(node *html.Node) string {
	var label strings.Builder
	for child := range node.Descendants() {
		if child.Type == html.TextNode {
			label.WriteString(child.Data)
		}
	}
	return normalizeGSILabel(label.String())
}

func gsiLink(page *url.URL, anchor *html.Node) *url.URL {
	for _, attr := range anchor.Attr {
		if attr.Key != "href" {
			continue
		}
		link, err := page.Parse(strings.TrimSpace(attr.Val))
		if err != nil || !isOfficialGSIURL(link) || link.RawQuery != "" || link.Fragment != "" {
			return nil
		}
		return link
	}
	return nil
}

func isOfficialGSIURL(link *url.URL) bool {
	return link.Scheme == "https" && link.User == nil && link.Port() == "" &&
		(link.Hostname() == "gsi.go.jp" || strings.HasSuffix(link.Hostname(), ".gsi.go.jp"))
}
