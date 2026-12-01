package services

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services/reporting"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
)

func TestImportClosedProductKeepsModelFamily(t *testing.T) {
	model := repo.EntityTemplateSummary{ID: uuid.New(), DefaultModelNumber: "CAGA 5", Family: "Textile"}
	rows := []reporting.ExportCSVRow{{Name: "Capiton"}, {Name: "Article sans modèle"}}
	require.NoError(t, matchCSVModels(rows, []repo.EntityTemplateSummary{model}, nil, map[int]CSVProductCorrection{
		2: {ModelNumber: "CAGA 5", Closed: true},
		3: {ModelNumber: "MANUEL", Closed: true},
	}))
	require.Equal(t, "Textile", rows[0].Family)
	require.Empty(t, rows[1].Family)
	for _, row := range rows {
		require.Contains(t, row.Fields, reporting.ExportItemFields{Name: "Produit Fermé", Value: "Oui"})
	}
}
