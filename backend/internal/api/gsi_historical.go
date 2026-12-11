package api

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const (
	gsiHistoricalIndex = "https://www.gsi.go.jp/kohokocho/kakosai202001.html"
	gsiTileCatalog     = "https://maps.gsi.go.jp/development/ichiran.html"
	arakawa2019Page    = "https://www.gsi.go.jp/BOUSAI/R1.taihuu19gou.html"
	arakawa2019ZIP     = "https://www1.gsi.go.jp/geowww/201910/shinsui/shinsui_rinkaku.zip"
	arakawa2019Tile    = "20191012typhoon19_arakawa_1014dansaizu"
	arakawa2019Scope   = "荒川水系(入間川・越辺川・都幾川)"
	arakawa2019Member  = "荒川水系（入間川・越辺川・都幾川）_20191018.geojson"
	arakawa2019SHA256  = "2199b264cf73fb2a4d9ce453f91dbcb27f9778abd78e525614f1f07a3905331e"
)

type gsiHistoricalEvidence struct {
	forecastArea  string
	floodTitle    string
	firstReportAt time.Time
	lastReportAt  time.Time
	sources       []string
}

// Reviewed link for the Iruma episode. The JMA report identifies Typhoon 19,
// and MLIT attributes flooding of the same rivers to that storm. The GSI
// layer describes the aftermath, so its later reference time is expected.
var arakawa2019Evidence = gsiHistoricalEvidence{
	forecastArea: "830304006400", floodTitle: "入間川流域氾濫発生情報",
	firstReportAt: time.Date(2019, 10, 12, 19, 40, 0, 0, japanTime),
	lastReportAt:  time.Date(2019, 10, 13, 21, 40, 0, 0, japanTime),
	sources: []string{
		"https://www.data.jma.go.jp/stats/data/bosai/report/2019/20191012/20191012.html",
		"https://www.ktr.mlit.go.jp/saigai/arajo_dis00085.html",
		gsiTileCatalog + "#t" + arakawa2019Tile,
	},
}

func (e gsiHistoricalEvidence) confirms(d disaster) bool {
	return d.EventID == e.forecastArea && d.Name == e.floodTitle &&
		d.ObservedAt.Equal(e.firstReportAt) && !d.FloodConfirmedThrough.After(e.lastReportAt)
}

func (catalog gsiCatalog) historicalArakawaMap(ctx context.Context, page *url.URL, data []byte) (gsiMap, error) {
	if page.String() != arakawa2019Page {
		return gsiMap{}, nil
	}
	confirmed, err := isArakawa2019Archive(data, page)
	if err != nil || !confirmed {
		return gsiMap{}, err
	}
	tiles, err := getFloodResource(ctx, catalog.client, gsiTileCatalog, 2<<20)
	if err != nil {
		return gsiMap{}, err
	}
	at, err := arakawa2019TileTime(tiles)
	if err != nil || !at.Equal(time.Date(2019, 10, 14, 16, 0, 0, 0, japanTime)) {
		return gsiMap{}, err
	}
	return gsiMap{
		page: page.String(), download: arakawa2019ZIP, arakawaBasin: true, year: 2019,
		rivers: []string{"入間川", "越辺川", "都幾川"}, observedAt: at,
		archiveMember: arakawa2019Member,
		archiveSHA256: arakawa2019SHA256,
		historical:    &arakawa2019Evidence,
	}, nil
}

func isArakawa2019Archive(data []byte, page *url.URL) (bool, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return false, err
	}
	var namedEvent bool
	var archiveLinks, layerLinks int
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "h1" && htmlLabel(n) == "令和元年東日本台風に関する情報" {
			namedEvent = true
		}
		if n.Data != "a" {
			continue
		}
		if link := gsiLink(page, n); link != nil && link.String() == arakawa2019ZIP {
			label := htmlLabel(n)
			if strings.Contains(label, "浸水範囲の輪郭線") && strings.Contains(label, "GeoJSON") &&
				strings.Contains(htmlLabel(n.Parent), arakawa2019Scope) {
				archiveLinks++
			}
		}
		for _, attr := range n.Attr {
			if attr.Key != "href" {
				continue
			}
			link, err := url.Parse(attr.Val)
			if err != nil || !isOfficialGSIURL(link) || link.Hostname() != "maps.gsi.go.jp" {
				continue
			}
			_, params, _ := strings.Cut(link.Fragment, "&")
			query, err := url.ParseQuery(params)
			if err == nil && len(query["lcd"]) == 1 && query.Get("lcd") == arakawa2019Tile {
				layerLinks++
			}
		}
	}
	return namedEvent && archiveLinks == 1 && layerLinks == 1, nil
}

func arakawa2019TileTime(data []byte) (time.Time, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return time.Time{}, err
	}
	var matches []time.Time
	for heading := range doc.Descendants() {
		if heading.Type != html.ElementNode || heading.Data != "h4" ||
			htmlLabel(heading) != "令和元年台風第19号浸水推定段彩図"+arakawa2019Scope {
			continue
		}
		for _, attr := range heading.Attr {
			if attr.Key != "id" || attr.Val != "t"+arakawa2019Tile {
				continue
			}
			for n := heading.NextSibling; n != nil; n = n.NextSibling {
				if n.Type != html.ElementNode {
					continue
				}
				if n.Data == "table" {
					matches = append(matches, gsiObservedAt(htmlLabel(n), 2019))
					break
				}
				if len(n.Data) == 2 && n.Data[0] == 'h' {
					break
				}
			}
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	return time.Time{}, nil
}
