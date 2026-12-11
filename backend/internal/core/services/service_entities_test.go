package services

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
)

// TestEntityService_CsvImport_AssetIDIdempotent verifies that re-importing the
// same CSV file (rows matched by their existing import ref) does not consume a
// new auto-incremented asset ID on every run.
//
// Regression test for https://github.com/sysadminsmedia/homebox/issues/1100
// ("Importing a File with import_ref increments asset-id"): the first import
// assigns an asset ID, and subsequent imports of the unchanged file must leave
// that asset ID untouched.
func TestEntityService_CsvImport_AssetIDIdempotent(t *testing.T) {
	ctx := context.Background()

	grp, err := tRepos.Groups.GroupCreate(ctx, "csv-assetid-"+fk.Str(4), uuid.Nil)
	require.NoError(t, err)

	csv := "HB.import_ref,HB.location,HB.name,HB.quantity\n" +
		"ref-1,Loc A,Widget,1\n"

	// First import: creates the item and assigns an auto-incremented asset ID.
	n, err := tSvc.Entities.CsvImport(ctx, grp.ID, strings.NewReader(csv))
	require.NoError(t, err)
	require.Equal(t, 1, n)

	first, err := tRepos.Entities.GetByRef(ctx, grp.ID, "ref-1")
	require.NoError(t, err)
	require.False(t, first.AssetID.Nil(), "first import should assign an asset ID")

	// Re-import the exact same file. The row is matched by its import ref and
	// updated in place, so the asset ID must remain stable.
	n, err = tSvc.Entities.CsvImport(ctx, grp.ID, strings.NewReader(csv))
	require.NoError(t, err)
	require.Equal(t, 1, n)

	second, err := tRepos.Entities.GetByRef(ctx, grp.ID, "ref-1")
	require.NoError(t, err)

	require.Equal(t, second.ID, first.ID, "re-import must update the same entity")
	require.Equal(t, first.AssetID, second.AssetID, "re-import must not change the asset ID")
}

// TestEntityService_CsvImport_AssetIDAutoIncrement guards the auto-increment
// path that issue #1100's fix must preserve: genuinely new items imported in a
// single file still receive distinct, sequential asset IDs.
func TestEntityService_CsvImport_AssetIDAutoIncrement(t *testing.T) {
	ctx := context.Background()

	grp, err := tRepos.Groups.GroupCreate(ctx, "csv-assetid-inc-"+fk.Str(4), uuid.Nil)
	require.NoError(t, err)

	csv := "HB.import_ref,HB.location,HB.name,HB.quantity\n" +
		"ref-a,Loc A,Widget A,1\n" +
		"ref-b,Loc A,Widget B,1\n"

	n, err := tSvc.Entities.CsvImport(ctx, grp.ID, strings.NewReader(csv))
	require.NoError(t, err)
	require.Equal(t, 2, n)

	a, err := tRepos.Entities.GetByRef(ctx, grp.ID, "ref-a")
	require.NoError(t, err)
	b, err := tRepos.Entities.GetByRef(ctx, grp.ID, "ref-b")
	require.NoError(t, err)

	require.False(t, a.AssetID.Nil())
	require.False(t, b.AssetID.Nil())
	require.NotEqual(t, a.AssetID, b.AssetID, "distinct new items must get distinct asset IDs")
}


func TestEntityService_CsvImport_FourthLevelObject(t *testing.T) {
	ctx := context.Background()

	grp, err := tRepos.Groups.GroupCreate(ctx, "csv-level4-"+fk.Str(4), uuid.Nil)
	require.NoError(t, err)

	csv := "Subfolder-level1;Subfolder-level2;Subfolder-level3;Subfolder-level4;HB.name;HB.model_number;HB.quantity\n" +
		"A;B;C;D;Object L4;REF-L4;3\n"

	n, err := tSvc.Entities.CsvImport(ctx, grp.ID, strings.NewReader(csv))
	require.NoError(t, err)
	require.Equal(t, 1, n)

	entities, err := tRepos.Entities.GetAll(ctx, grp.ID)
	require.NoError(t, err)

	byName := make(map[string]repo.EntityOut, len(entities))
	for _, entity := range entities {
		byName[entity.Name] = entity
	}

	item, ok := byName["Object L4"]
	require.True(t, ok, "level-4 object was not created")
	require.NotNil(t, item.Parent)
	require.Equal(t, "D", item.Parent.Name)
	require.Equal(t, float64(3), item.Quantity)
	require.Equal(t, "REF-L4", item.ModelNumber)

	level4, ok := byName["D"]
	require.True(t, ok, "level-4 location was not created")
	require.NotNil(t, level4.Parent)
	require.Equal(t, "C", level4.Parent.Name)

	level3, ok := byName["C"]
	require.True(t, ok)
	require.NotNil(t, level3.Parent)
	require.Equal(t, "B", level3.Parent.Name)

	level2, ok := byName["B"]
	require.True(t, ok)
	require.NotNil(t, level2.Parent)
	require.Equal(t, "A", level2.Parent.Name)
}

func TestImportCatalogCSVRequiresCorrectionsBeforeWriting(t *testing.T) {
	ctx := context.Background()
	grp, err := tRepos.Groups.GroupCreate(ctx, "catalog-import-"+fk.Str(4), uuid.Nil)
	require.NoError(t, err)

	ref := "CATALOG-" + fk.Str(8)
	model, err := tRepos.EntityTemplates.Create(ctx, grp.ID, repo.EntityTemplateCreate{
		Name: "Catalog model", DefaultModelNumber: &ref, Family: "Quincaillerie",
	})
	require.NoError(t, err)

	csv := "HB.import_ref,HB.location,Item name,Quantity,Model number\n" +
		"matched,Warehouse,Matched,1," + strings.ToLower(ref) + "\n" +
		"corrected,Warehouse,Corrected,2,UNKNOWN\n" +
		"missing,Warehouse,Missing,0,\n"

	_, err = tSvc.Entities.ImportCatalogCSV(ctx, grp.ID, strings.NewReader(csv), nil, nil)
	var issues CSVModelIssues
	require.ErrorAs(t, err, &issues)
	require.Len(t, issues, 2)
	require.Equal(t, 3, issues[0].Row)
	require.Equal(t, "unknown", issues[0].Reason)
	require.Equal(t, "missing", issues[1].Reason)
	items, err := tRepos.Entities.GetAll(ctx, grp.ID)
	require.NoError(t, err)
	require.Empty(t, items)

	var steps []int
	count, err := tSvc.Entities.ImportCatalogCSV(ctx, grp.ID, strings.NewReader(csv), map[int]uuid.UUID{3: model.ID, 4: model.ID}, func(done, total int) {
		require.Equal(t, 3, total)
		steps = append(steps, done)
	})
	require.NoError(t, err)
	require.Equal(t, 3, count)
	require.Equal(t, []int{0, 1, 2}, steps)
	for _, key := range []string{"matched", "corrected", "missing"} {
		item, err := tRepos.Entities.GetByRef(ctx, grp.ID, key)
		require.NoError(t, err)
		require.Equal(t, ref, item.ModelNumber)
		require.Contains(t, lo.Map(item.Fields, func(field repo.EntityFieldData, _ int) string {
			return field.Name + ":" + field.TextValue
		}), "HB.family:Quincaillerie")
	}
}

func TestImportCatalogCSVReplacesProductInSameLocation(t *testing.T) {
	ctx := context.Background()
	grp, err := tRepos.Groups.GroupCreate(ctx, "upsert-import-"+fk.Str(4), uuid.Nil)
	require.NoError(t, err)
	ref := "UPSERT-" + fk.Str(8)
	_, err = tRepos.EntityTemplates.Create(ctx, grp.ID, repo.EntityTemplateCreate{Name: "Upsert test", DefaultModelNumber: &ref})
	require.NoError(t, err)

	header := "Subfolder-level1;Subfolder-level2;HB.name;HB.model_number;HB.quantity\n"
	for _, csv := range []string{
		"A;B;Ancien nom;" + ref + ";12\nA;C;Autre emplacement;" + ref + ";4\n",
		"A;B;Nouveau nom;" + strings.ToLower(ref) + ";3\n",
	} {
		_, err := tSvc.Entities.ImportCatalogCSV(ctx, grp.ID, strings.NewReader(header+csv), nil, nil)
		require.NoError(t, err)
	}

	items, err := tRepos.Entities.GetAll(ctx, grp.ID)
	require.NoError(t, err)
	quantities := map[string][]float64{}
	for _, item := range items {
		if item.ModelNumber == ref {
			quantities[item.Name] = append(quantities[item.Name], item.Quantity)
		}
	}
	require.Equal(t, map[string][]float64{"Nouveau nom": {3}, "Autre emplacement": {4}}, quantities)

	// Multiple source locations must not block importing that reference into a new one.
	_, err = tSvc.Entities.ImportCatalogCSV(ctx, grp.ID, strings.NewReader(header+"A;D;Nouveau stock;"+ref+";2\n"), nil, nil)
	require.NoError(t, err)
	items, err = tRepos.Entities.GetAll(ctx, grp.ID)
	require.NoError(t, err)
	require.Len(t, lo.Filter(items, func(item repo.EntityOut, _ int) bool { return item.ModelNumber == ref }), 3)

	moveRef := ref + "-MOVE"
	_, err = tRepos.EntityTemplates.Create(ctx, grp.ID, repo.EntityTemplateCreate{Name: "Move test", DefaultModelNumber: &moveRef})
	require.NoError(t, err)
	var originalID uuid.UUID
	var originalParent uuid.UUID
	for _, location := range []string{"B", "C"} {
		_, err := tSvc.Entities.ImportCatalogCSV(ctx, grp.ID, strings.NewReader(header+"A;"+location+";Article déplacé;"+moveRef+";5\n"), nil, nil)
		require.NoError(t, err)
		items, err := tRepos.Entities.GetAll(ctx, grp.ID)
		require.NoError(t, err)
		matches := lo.Filter(items, func(item repo.EntityOut, _ int) bool { return item.ModelNumber == moveRef })
		require.Len(t, matches, 1)
		require.NotNil(t, matches[0].Parent)
		if location == "B" {
			originalID = matches[0].ID
			originalParent = matches[0].Parent.ID
		} else {
			require.Equal(t, originalID, matches[0].ID)
			require.NotEqual(t, originalParent, matches[0].Parent.ID)
			require.Equal(t, "C", matches[0].Parent.Name)
		}
	}
}

func TestImportCatalogCSVRequiresCorrectionsBeforeWritingWithoutNameColumn(t *testing.T) {
	ctx := context.Background()
	grp, err := tRepos.Groups.GroupCreate(ctx, "reference-import-"+fk.Str(4), uuid.Nil)
	require.NoError(t, err)

	ref := "KNOWN-" + fk.Str(8)
	model, err := tRepos.EntityTemplates.Create(ctx, grp.ID, repo.EntityTemplateCreate{
		Name: "Catalog product", DefaultModelNumber: &ref,
	})
	require.NoError(t, err)

	csv := "Subfolder-level1;Subfolder-level2;HB.model_number;HB.quantity\n" +
		"Warehouse;Known;" + ref + ";3\n" +
		"Warehouse;Corrected;UNKNOWN;2\n" +
		"Warehouse;Manual;OTHER;1\n" +
		"Warehouse;Empty;;\n"
	_, err = tSvc.Entities.ImportCatalogCSV(ctx, grp.ID, strings.NewReader(csv), nil, nil)
	var issues CSVModelIssues
	require.ErrorAs(t, err, &issues)
	require.Len(t, issues, 2)
	require.Equal(t, 3, issues[0].Row)
	require.Equal(t, "UNKNOWN", issues[0].Reference)
	require.Equal(t, "unknown", issues[0].Reason)
	items, err := tRepos.Entities.GetAll(ctx, grp.ID)
	require.NoError(t, err)
	require.Empty(t, items)

	count, err := tSvc.Entities.ImportCatalogCSV(ctx, grp.ID, strings.NewReader(csv),
		map[int]uuid.UUID{3: model.ID}, nil, map[int]CSVProductCorrection{4: {ModelNumber: "MANUAL"}})
	require.NoError(t, err)
	require.Equal(t, 4, count)
	items, err = tRepos.Entities.GetAll(ctx, grp.ID)
	require.NoError(t, err)
	require.Len(t, lo.Filter(items, func(item repo.EntityOut, _ int) bool {
		return item.Name == model.Name && item.ModelNumber == ref
	}), 2)
	require.True(t, lo.ContainsBy(items, func(item repo.EntityOut) bool {
		return item.Name == "MANUAL" && item.ModelNumber == "MANUAL"
	}))
	require.True(t, lo.ContainsBy(items, func(item repo.EntityOut) bool {
		return item.Name == "Empty" && item.ModelNumber == ""
	}))
}

func TestImportCatalogCSVWithRootLocationsOnly(t *testing.T) {
	ctx := context.Background()
	grp, err := tRepos.Groups.GroupCreate(ctx, "csv-root-"+fk.Str(4), uuid.Nil)
	require.NoError(t, err)

	csv := "\uFEFFSubfolder-level1\r\nACC\r\nCRO\r\nACC\r\n"
	count, err := tSvc.Entities.ImportCatalogCSV(ctx, grp.ID, strings.NewReader(csv), nil, nil)
	require.NoError(t, err)
	require.Equal(t, 3, count)

	tree, err := tRepos.Entities.Tree(ctx, grp.ID, repo.TreeQuery{WithItems: false})
	require.NoError(t, err)
	require.Len(t, tree, 2)
	require.ElementsMatch(t, []string{"ACC", "CRO"}, lo.Map(tree, func(root repo.TreeItem, _ int) string {
		require.Empty(t, root.Children)
		return root.Name
	}))
}
