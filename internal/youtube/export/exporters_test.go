package export

import (
	"testing"

	"github.com/Arvind215271/yt2bulk/internal/logger"
	"github.com/Arvind215271/yt2bulk/internal/youtube/fields"
)

func TestExporters(t *testing.T) {
	data := ExportData{
		"title":             "Test Video",
		"description_links": []string{"https://example.com"},
	}
	_, _ = fields.NewPlanner([]string{"title", "description_links"}, logger.New("test"))

	service := NewService(logger.New("test"))

	formats := []Format{FormatTXT, FormatLinksTXT, FormatLinksJSON, FormatTitlesTXT, FormatTitlesJSON}

	for _, format := range formats {
		t.Run(string(format), func(t *testing.T) {
			_, err := service.exportData(format, data)
			if err != nil {
				t.Fatalf("failed to export with format %s: %v", format, err)
			}
		})
	}
}
