package reporting

import (
	"context"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
)

// IOSheet is the representation of a CSV/TSV sheet that is used for importing/exporting
// items from homebox. It is used to read/write the data from/to a CSV/TSV file given
// the standard format of the file.
//
// See ExportCSVRow for the format of the data in the sheet.
type IOSheet struct {
	headers []string
	custom  []int
	index   map[string]int
	Rows    []ExportCSVRow
}

func (s *IOSheet) indexHeaders() {
	s.index = make(map[string]int)

	for i, h := range s.headers {
		if strings.HasPrefix(h, "HB.field") {
			s.custom = append(s.custom, i)
		}

		if strings.HasPrefix(h, "HB.") || strings.HasPrefix(h, "Subfolder-level") {
			s.index[h] = i
		}
	}
}

// primaryCSVTag returns the primary header name from a csv struct tag which
// may contain alternatives separated by '|'. For example: "HB.tags|HB.labels"
// will return "HB.tags".
func primaryCSVTag(tag string) string {
	if tag == "" {
		return ""
	}
	if i := strings.Index(tag, "|"); i >= 0 {
		return strings.TrimSpace(tag[:i])
	}
	return tag
}

// csvTagAlternatives splits a tag with alternatives separated by '|'.
func csvTagAlternatives(tag string) []string {
	if tag == "" {
		return nil
	}
	parts := strings.Split(tag, "|")
	return lo.Map(parts, func(s string, _ int) string {
		return strings.TrimSpace(s)
	})
}

// findColumnForTag tries to find a column index for a csv tag. The tag may
// contain multiple alternatives separated by '|'. It will return the first
// matching column index it finds.
func (s *IOSheet) findColumnForTag(tag string) (int, bool) {
	if s.index == nil {
		s.indexHeaders()
	}

	// Try primary tag first and then alternatives.
	alts := csvTagAlternatives(tag)
	if len(alts) == 0 {
		return s.GetColumn(tag)
	}

	for _, t := range alts {
		if col, ok := s.GetColumn(t); ok {
			return col, true
		}
	}

	return 0, false
}

func (s *IOSheet) GetColumn(str string) (col int, ok bool) {
	if s.index == nil {
		s.indexHeaders()
	}

	col, ok = s.index[str]
	return
}

// Read reads a CSV/TSV and populates the "Rows" field with the data from the sheet
// Custom Fields are supported via the `HB.field.*` headers. The `HB.field.*` the "Name"
// of the field is the part after the `HB.field.` prefix. Additionally, Custom Fields with
// no value are excluded from the row.Fields slice, this includes empty strings.
//
// Note That
//   - the first row is assumed to be the header
//   - at least 1 row of data is required
//   - rows and columns must be rectangular (i.e. all rows must have the same number of columns)
func (s *IOSheet) Read(data io.Reader) error {
	sheet, err := readRawCsv(data)
	if err != nil {
		return err
	}

	if len(sheet) < 2 {
		return fmt.Errorf("sheet must have at least 1 row of data (header + 1)")
	}

	s.index = nil
	s.custom = nil
	s.headers = sheet[0]
	for i, header := range s.headers {
		header = strings.TrimSpace(strings.TrimPrefix(header, "\uFEFF"))
		switch strings.ToLower(header) {
		case "hp.family":
			header = "HB.family"
		case "item name":
			header = "HB.name"
		case "model number":
			header = "HB.model_number"
		case "quantity":
			header = "HB.quantity"
		}
		s.headers[i] = header
	}
	_, level1 := s.GetColumn("Subfolder-level1")
	_, level2 := s.GetColumn("Subfolder-level2")

	// Subfolder columns must form one continuous hierarchy. This makes level 4
	// safe to import while preventing spreadsheets such as level1, level2,
	// level4 (or level4 on its own) from silently dropping part of the path.
	highestLevel := 0
	for _, header := range s.headers {
		const prefix = "Subfolder-level"
		if !strings.HasPrefix(header, prefix) {
			continue
		}
		level, err := strconv.Atoi(strings.TrimPrefix(header, prefix))
		if err == nil && level > highestLevel {
			highestLevel = level
		}
	}

	if highestLevel > 0 {
		if !level1 || !level2 {
			return fmt.Errorf("Subfolder-level1 and Subfolder-level2 must be provided together")
		}
		for level := 1; level <= highestLevel; level++ {
			if _, ok := s.GetColumn(fmt.Sprintf("Subfolder-level%d", level)); !ok {
				return fmt.Errorf("Subfolder-level%d is missing from the location hierarchy", level)
			}
		}
	} else {
		if _, _, err := parseHeaders(s.headers); err != nil {
			return err
		}
	}
	s.Rows = make([]ExportCSVRow, len(sheet)-1)

	for i, row := range sheet[1:] {
		if len(row) != len(s.headers) {
			return fmt.Errorf("row has %d columns, expected %d", len(row), len(s.headers))
		}

		rowData := ExportCSVRow{}

		st := reflect.TypeOf(ExportCSVRow{})

		for i := 0; i < st.NumField(); i++ {
			field := st.Field(i)
			tag := field.Tag.Get("csv")
			if tag == "" || tag == "-" {
				continue
			}

			col, ok := s.findColumnForTag(tag)
			if !ok {
				continue
			}

			val := row[col]

			var v interface{}

			switch field.Type {
			case reflect.TypeOf(""):
				v = val
			case reflect.TypeOf(int(0)):
				v = parseInt(val)
			case reflect.TypeOf(bool(false)):
				v = parseBool(val)
			case reflect.TypeOf(float64(0)):
				v = parseFloat(val)

			// Custom Types
			case reflect.TypeOf(types.Date{}):
				v = types.DateFromString(val)
			case reflect.TypeOf(repo.AssetID(0)):
				v, _ = repo.ParseAssetID(val)
			case reflect.TypeOf(LocationString{}):
				v = parseLocationString(val)
			case reflect.TypeOf(TagString{}):
				v = parseTagString(val)
			}

			log.Debug().
				Str("tag", tag).
				Interface("val", v).
				Str("type", fmt.Sprintf("%T", v)).
				Msg("parsed value")

			// Nil values are not allowed at the moment. This may change.
			if v == nil {
				return fmt.Errorf("could not convert %q to %s", val, field.Type)
			}

			ptrField := reflect.ValueOf(&rowData).Elem().Field(i)
			ptrField.Set(reflect.ValueOf(v))
		}

		for _, col := range s.custom {
			colName := strings.TrimPrefix(s.headers[col], "HB.field.")
			customVal := row[col]
			if customVal == "" {
				continue
			}

			rowData.Fields = append(rowData.Fields, ExportItemFields{
				Name:  colName,
				Value: customVal,
			})
		}

		if level1 {
			for level := 1; ; level++ {
				col, ok := s.GetColumn(fmt.Sprintf("Subfolder-level%d", level))
				if !ok { break }
				rowData.FolderPath = append(rowData.FolderPath, strings.TrimSpace(row[col]))
			}
			for len(rowData.FolderPath) > 0 && rowData.FolderPath[len(rowData.FolderPath)-1] == "" {
				rowData.FolderPath = rowData.FolderPath[:len(rowData.FolderPath)-1]
			}
			// Some inventory exports represent a root location in level 2
			// (",Root") instead of level 1 ("Root,"). Accept that common shape
			// by shifting leading empty levels away. Empty gaps inside a real
			// hierarchy are still rejected.
			for len(rowData.FolderPath) > 0 && rowData.FolderPath[0] == "" {
				rowData.FolderPath = rowData.FolderPath[1:]
			}
			for _, name := range rowData.FolderPath {
				if name == "" || len(name) > 255 { return fmt.Errorf("row %d: invalid location name or missing parent", i+2) }
			}
			rowData.Location = rowData.FolderPath
			rowData.LocationOnly = rowData.IsLocation || strings.TrimSpace(rowData.Name) == ""
			// In the compact location-column format, an empty HB.name means this row
			// exists only to ensure the location path exists. Ignore object-only
			// columns on such rows so stray spreadsheet values cannot turn a
			// location row into an invalid object import.
			if rowData.LocationOnly {
				rowData.Name = ""
				rowData.ModelNumber = ""
				rowData.Quantity = 0
			}
		} else if rowData.IsLocation {
			rowData.Location = append(rowData.Location, rowData.Name)
			rowData.LocationOnly = true
		}
		s.Rows[i] = rowData
	}

	return nil
}

// ReadItems writes the sheet to a writer.
func (s *IOSheet) ReadItems(ctx context.Context, entities []repo.EntityOut, gid uuid.UUID, repos *repo.AllRepos, hbURL string) error {
	s.Rows = make([]ExportCSVRow, len(entities))

	extraHeaders := map[string]struct{}{}
	entitiesByID := lo.SliceToMap(entities, func(item repo.EntityOut) (uuid.UUID, repo.EntityOut) {
		return item.ID, item
	})

	for i := range entities {
		item := entities[i]

		var locString LocationString
		var parentImportRef string
		if item.Parent != nil {
			locationParentID := item.Parent.ID

			if parent, ok := entitiesByID[item.Parent.ID]; ok && parent.EntityType != nil && !parent.EntityType.IsLocation {
				parentImportRef = parent.ImportRef
				locationParentID = uuid.Nil
				if parent.Parent != nil {
					locationParentID = parent.Parent.ID
				}
			}

			if locationParentID != uuid.Nil {
				locPaths, err := repos.Entities.PathForEntity(ctx, gid, locationParentID)
				if err != nil {
					log.Error().Err(err).Msg("could not get entity path")
					return err
				}

				locString = fromPathSlice(locPaths)
			}
		}

		tagString := lo.Map(item.Tags, func(l repo.TagSummary, _ int) string {
			return l.Name
		})

		url := generateEntityURL(item, hbURL)

		customFields := lo.Map(item.Fields, func(f repo.EntityFieldData, _ int) ExportItemFields {
			extraHeaders[f.Name] = struct{}{}
			return ExportItemFields{
				Name:  f.Name,
				Value: f.TextValue,
			}
		})

		isLocation := item.EntityType != nil && item.EntityType.IsLocation
		folderPath := append(LocationString{}, locString...)
		if isLocation { folderPath = append(folderPath, item.Name) }

		s.Rows[i] = ExportCSVRow{
			IsLocation: isLocation,
			FolderPath: folderPath,
			// fill struct
			Location: locString,
			TagStr:   tagString,

			ImportRef:       item.ImportRef,
			ParentImportRef: parentImportRef,
			AssetID:         item.AssetID,
			Name:            item.Name,
			Quantity:        item.Quantity,
			Description:     item.Description,
			Insured:         item.Insured,
			Archived:        item.Archived,
			URL:             url,

			PurchasePrice: item.PurchasePrice,
			PurchaseFrom:  item.PurchaseFrom,
			PurchaseDate:  item.PurchaseDate,

			Manufacturer: item.Manufacturer,
			ModelNumber:  item.ModelNumber,
			SerialNumber: item.SerialNumber,

			LifetimeWarranty: item.LifetimeWarranty,
			WarrantyExpires:  item.WarrantyExpires,
			WarrantyDetails:  item.WarrantyDetails,

			SoldTo:    item.SoldTo,
			SoldDate:  item.SoldDate,
			SoldPrice: item.SoldPrice,
			SoldNotes: item.SoldNotes,

			Notes:  item.Notes,
			Fields: customFields,
		}
	}

	// Extract and sort additional headers for deterministic output
	customHeaders := lo.Keys(extraHeaders)

	sort.Strings(customHeaders)

	st := reflect.TypeOf(ExportCSVRow{})

	// Write headers (use the primary tag when alternatives are provided)
	for i := 0; i < st.NumField(); i++ {
		field := st.Field(i)
		tag := field.Tag.Get("csv")
		if tag == "" || tag == "-" {
			continue
		}

		s.headers = append(s.headers, primaryCSVTag(tag))
	}

	depth := 2
	for _, row := range s.Rows {
		if len(row.FolderPath) > depth { depth = len(row.FolderPath) }
	}
	for level := 1; level <= depth; level++ {
		s.headers = append(s.headers, fmt.Sprintf("Subfolder-level%d", level))
	}

	for _, h := range customHeaders {
		s.headers = append(s.headers, "HB.field."+h)
	}

	return nil
}

func generateEntityURL(entity repo.EntityOut, d string) string {
	if entity.ID == uuid.Nil {
		return ""
	}
	prefix := "item"
	if entity.EntityType != nil && entity.EntityType.IsLocation {
		prefix = "location"
	}
	return fmt.Sprintf("%s/%s/%s", d, prefix, entity.ID.String())
}

// CSV writes the current sheet to a 2d array, for compatibility with TSV/CSV files.
func (s *IOSheet) CSV() ([][]string, error) {
	memcsv := make([][]string, len(s.Rows)+1)

	memcsv[0] = s.headers

	// use struct tags in rows to dertmine column order
	for i, row := range s.Rows {
		rowIdx := i + 1

		memcsv[rowIdx] = make([]string, len(s.headers))

		st := reflect.TypeOf(row)

		for i := 0; i < st.NumField(); i++ {
			field := st.Field(i)
			tag := field.Tag.Get("csv")
			if tag == "" || tag == "-" {
				continue
			}

			col, ok := s.findColumnForTag(tag)
			if !ok {
				continue
			}

			val := reflect.ValueOf(row).Field(i)

			var v string

			switch field.Type {
			case reflect.TypeOf(""):
				v = val.String()
			case reflect.TypeOf(int(0)):
				v = strconv.Itoa(int(val.Int()))
			case reflect.TypeOf(bool(false)):
				v = strconv.FormatBool(val.Bool())
			case reflect.TypeOf(float64(0)):
				v = strconv.FormatFloat(val.Float(), 'f', -1, 64)

			// Custom Types
			case reflect.TypeOf(types.Date{}):
				v = val.Interface().(types.Date).String()
			case reflect.TypeOf(repo.AssetID(0)):
				v = val.Interface().(repo.AssetID).String()
			case reflect.TypeOf(LocationString{}):
				v = val.Interface().(LocationString).String()
			case reflect.TypeOf(TagString{}):
				v = val.Interface().(TagString).String()
			default:
				log.Debug().Str("type", field.Type.String()).Msg("unknown type")
			}

			memcsv[rowIdx][col] = v
		}

		for level, name := range row.FolderPath {
			if col, ok := s.GetColumn(fmt.Sprintf("Subfolder-level%d", level+1)); ok {
				memcsv[rowIdx][col] = name
			}
		}

		for _, f := range row.Fields {
			col, ok := s.GetColumn("HB.field." + f.Name)
			if !ok {
				continue
			}

			memcsv[i+1][col] = f.Value
		}
	}

	return memcsv, nil
}

// CompactCSV is the collection exchange format. It supports four
// location levels. Location rows have no object fields, so importing them cannot
// accidentally create objects.
func (s *IOSheet) CompactCSV() ([][]string, error) {
	rows := [][]string{{"Subfolder-level1", "Subfolder-level2", "Subfolder-level3", "Subfolder-level4", "HB.name", "HB.model_number", "HB.quantity", "HB.family"}}
	includeClosed := lo.ContainsBy(s.Rows, func(row ExportCSVRow) bool { return row.ClosedProduct })
	if includeClosed {
		rows[0] = append(rows[0], "HB.field.Produit Fermé")
	}
	key := func(path LocationString) string {
		names := make([]string, len(path))
		for i, name := range path {
			names[i] = strings.ToLower(strings.TrimSpace(name))
		}
		return fmt.Sprintf("%q", names)
	}

	// A row for an object or a child location already represents every parent
	// in its path. Emit a standalone location only when no other row covers it.
	covered := make(map[string]bool)
	for _, row := range s.Rows {
		if len(row.FolderPath) > 4 {
			return nil, fmt.Errorf("compact CSV supports only four location levels; use a full ZIP backup for deeper hierarchies")
		}
		depth := len(row.FolderPath)
		if row.IsLocation {
			depth--
		}
		for level := 1; level <= depth; level++ {
			covered[key(row.FolderPath[:level])] = true
		}
	}
	emittedLocations := make(map[string]bool)
	for _, row := range s.Rows {
		if row.IsLocation {
			pathKey := key(row.FolderPath)
			if covered[pathKey] || emittedLocations[pathKey] {
				continue
			}
			emittedLocations[pathKey] = true
		}
		values := make([]string, len(rows[0]))
		copy(values, row.FolderPath)
		if !row.IsLocation {
			values[4] = row.Name
			values[5] = row.ModelNumber
			values[6] = strconv.FormatFloat(row.Quantity, 'f', -1, 64)
			values[7] = row.Family
			if row.ClosedProduct {
				values[8] = "Oui"
			}
		}
		rows = append(rows, values)
	}
	return rows, nil
}
