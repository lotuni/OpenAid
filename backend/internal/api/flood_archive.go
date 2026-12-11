package api

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
)

const niiFloodArchiveSource = "https://agora.ex.nii.ac.jp/cgi-bin/cps/report_xml.pl?id="

var archivedBulletinName = regexp.MustCompile(`^([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\.xml$`)

// ReplayFloodArchive feeds archived JMA XML into the same detection and GSI
// assessment pipeline as the public feed. It is available only with mock settlement.
func (api *API) ReplayFloodArchive(ctx context.Context, data []byte) (int, error) {
	if api.demo == nil {
		return 0, errors.New("flood archive replay requires mock settlement")
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return 0, fmt.Errorf("open JMA bulletin archive: %w", err)
	}
	reports := make([]receivedFloodReport, 0, len(archive.File))
	for _, entry := range archive.File {
		id := archivedBulletinName.FindStringSubmatch(entry.Name)
		if id == nil {
			return 0, fmt.Errorf("unexpected JMA archive entry %q", entry.Name)
		}
		reader, err := entry.Open()
		if err != nil {
			return 0, fmt.Errorf("open archived bulletin %s: %w", entry.Name, err)
		}
		xmlData, err := readFloodData(reader, 2<<20)
		reader.Close()
		if err != nil {
			return 0, fmt.Errorf("read archived bulletin %s: %w", entry.Name, err)
		}
		report, err := decodeFloodBulletin(niiFloodArchiveSource+id[1], xmlData)
		if err != nil {
			return 0, err
		}
		reports = append(reports, report)
	}
	registered, err := api.registerFloodReports(reports)
	if err != nil {
		return len(registered), err
	}
	count := len(registered)
	if err := newGSICatalog().assessFloods(ctx, api); err != nil {
		return count, fmt.Errorf("GSI inundation assessment: %w", err)
	}
	return count, nil
}
