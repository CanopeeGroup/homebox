package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services/reporting"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
)

type CSVReadError struct{ Err error }

func (e CSVReadError) Error() string { return fmt.Sprintf("invalid CSV: %v", e.Err) }
func (e CSVReadError) Unwrap() error { return e.Err }

type CSVModelIssue struct {
	Row       int    `json:"row"`
	Name      string `json:"name"`
	Reference string `json:"reference"`
	Location  string `json:"location"`
	Reason    string `json:"reason"`
}

type CSVModelIssues []CSVModelIssue

func (CSVModelIssues) Error() string { return "CSV rows require model corrections" }

type CSVProductCorrection struct {
	ModelNumber string `json:"modelNumber"`
	Closed      bool   `json:"closed"`
	Family      string `json:"family"`
	Skip        bool   `json:"skip"`
	KeepLocation bool  `json:"keepLocation"`
}

const closedProductLabel = "Produit Fermé"
const closedProductValue = "Oui"

func matchCSVModels(rows []reporting.ExportCSVRow, models []repo.EntityTemplateSummary, corrections map[int]uuid.UUID, productCorrections map[int]CSVProductCorrection) error {
	byID := make(map[uuid.UUID]repo.EntityTemplateSummary)
	byReference := make(map[string][]repo.EntityTemplateSummary)
	families := make(map[string]bool)
	for _, model := range models {
		if family := strings.TrimSpace(model.Family); family != "" && family != closedProductLabel {
			families[family] = true
		}
		ref := strings.TrimSpace(model.DefaultModelNumber)
		if ref != "" {
			model.DefaultModelNumber = ref
			byID[model.ID] = model
			key := strings.ToLower(ref)
			byReference[key] = append(byReference[key], model)
		}
	}

	var issues CSVModelIssues
	for i := range rows {
		row := &rows[i]
		if row.LocationOnly || (strings.TrimSpace(row.Name) == "" && strings.TrimSpace(row.ModelNumber) == "" && len(row.Location) == 0) {
			continue
		}

		product := productCorrections[i+2]
		if product.Skip {
			// Keep CSV row numbers stable. A location-only row reuses the normal path creation flow.
			location := row.Location
			*row = reporting.ExportCSVRow{}
			if product.KeepLocation && len(location) > 0 {
				row.Location = location
				row.LocationOnly = true
			}
			continue
		}
		manualReference := strings.TrimSpace(product.ModelNumber)
		if manualReference != "" && len(manualReference) > 255 {
			issues = append(issues, CSVModelIssue{Row: i + 2, Name: row.Name, Reference: manualReference, Location: strings.Join(row.Location, " / "), Reason: "invalid_reference"})
			continue
		}
		// Older CSV exports stored the closed-product marker in the family column.
		legacyClosed := strings.TrimSpace(row.Family) == closedProductLabel
		if legacyClosed {
			row.Family = ""
		}
		if family := strings.TrimSpace(product.Family); family != "" {
			if !families[family] {
				issues = append(issues, CSVModelIssue{Row: i + 2, Name: row.Name, Reference: row.ModelNumber, Location: strings.Join(row.Location, " / "), Reason: "invalid_family"})
				continue
			}
			row.Family = family
		}
		if product.Closed || legacyClosed {
			row.Fields = append(lo.Filter(row.Fields, func(field reporting.ExportItemFields, _ int) bool {
				return field.Name != closedProductLabel
			}), reporting.ExportItemFields{Name: closedProductLabel, Value: closedProductValue})
		}
		if manualReference != "" {
			matches := byReference[strings.ToLower(manualReference)]
			if len(matches) == 1 {
				applyCSVModel(row, matches[0])
			} else {
				row.ModelNumber = manualReference
				if strings.TrimSpace(row.Name) == "" {
					row.Name = manualReference
				}
			}
			continue
		}

		ref := strings.TrimSpace(row.ModelNumber)
		matches := byReference[strings.ToLower(ref)]
		reason := "unknown"
		if id, corrected := corrections[i+2]; corrected {
			if selected, ok := byID[id]; ok {
				applyCSVModel(row, selected)
				continue
			}
			reason = "unavailable"
		} else if len(matches) == 1 {
			applyCSVModel(row, matches[0])
			continue
		} else if len(matches) > 1 {
			reason = "ambiguous"
		} else if ref == "" {
			reason = "missing"
		}
		issues = append(issues, CSVModelIssue{Row: i + 2, Name: row.Name, Reference: ref, Location: strings.Join(row.Location, " / "), Reason: reason})
	}
	if len(issues) > 0 {
		return issues
	}
	return nil
}

const inventoryFamilyField = "HB.family"

func applyCSVModel(row *reporting.ExportCSVRow, model repo.EntityTemplateSummary) {
	row.ModelNumber = model.DefaultModelNumber
	if strings.TrimSpace(row.Name) == "" {
		row.Name = model.Name
	}
	if strings.TrimSpace(row.Name) == "" {
		row.Name = row.ModelNumber
	}
	if strings.TrimSpace(row.Family) == "" {
		row.Family = strings.TrimSpace(model.Family)
	}
}

// exportModelFamilies uses the catalog reference shared by imported and manually created items.
// Conflicting families for a reference are left blank.
func (svc *EntityService) exportModelFamilies(ctx context.Context, gid uuid.UUID) (func(repo.EntityOut) string, error) {
	models, err := svc.repo.EntityTemplates.GetAll(ctx, gid)
	if err != nil {
		return nil, err
	}
	families := make(map[string]string)
	for _, model := range models {
		key := strings.ToLower(strings.TrimSpace(model.DefaultModelNumber))
		if key == "" {
			continue
		}
		if previous, found := families[key]; found && previous != model.Family {
			families[key] = ""
		} else {
			families[key] = model.Family
		}
	}
	return func(item repo.EntityOut) string {
		for _, field := range item.Fields {
			if field.Name == inventoryFamilyField && strings.TrimSpace(field.TextValue) != "" && strings.TrimSpace(field.TextValue) != closedProductLabel {
				return strings.TrimSpace(field.TextValue)
			}
		}
		return families[strings.ToLower(strings.TrimSpace(item.ModelNumber))]
	}, nil
}
