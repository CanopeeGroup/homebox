package repo

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestClosedProductsSharedBetweenCollections(t *testing.T) {
	ctx := context.Background()
	source, err := tRepos.Groups.GroupCreate(ctx, "closed-source", uuid.Nil)
	require.NoError(t, err)
	existing, err := tRepos.Groups.GroupCreate(ctx, "closed-existing", uuid.Nil)
	require.NoError(t, err)
	reference := "CLOSED-" + uuid.NewString()

	create := func(gid uuid.UUID, name, field, value string) uuid.UUID {
		t.Helper()
		itemType, err := tRepos.EntityTypes.GetDefault(ctx, gid, false)
		require.NoError(t, err)
		item, err := tRepos.Entities.Create(ctx, gid, EntityCreate{
			Name: name, ModelNumber: reference, EntityTypeID: itemType.ID,
		})
		require.NoError(t, err)
		t.Cleanup(func() { _ = tRepos.Entities.DeleteByGroup(ctx, gid, item.ID) })
		_, err = tRepos.Entities.UpdateByGroup(ctx, gid, EntityUpdate{
			ID: item.ID, Name: name, ModelNumber: reference, EntityTypeID: itemType.ID,
			Fields: []EntityFieldData{{Name: field, Type: "text", TextValue: value}},
		})
		require.NoError(t, err)
		return item.ID
	}
	sourceID := create(source.ID, "000 Shared closed product", "Produit Fermé", "Oui")
	existingID := create(existing.ID, "001 Local duplicate", "HB.family", "Produit Fermé")
	future, err := tRepos.Groups.GroupCreate(ctx, "closed-future", uuid.Nil)
	require.NoError(t, err)
	itemType, err := tRepos.EntityTypes.GetDefault(ctx, future.ID, false)
	require.NoError(t, err)
	stockItem, err := tRepos.Entities.Create(ctx, future.ID, EntityCreate{
		Name: "Stock without marker", ModelNumber: reference, EntityTypeID: itemType.ID,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = tRepos.Entities.DeleteByGroup(ctx, future.ID, stockItem.ID) })
	closed, err := tRepos.Entities.IsClosedProduct(ctx, stockItem)
	require.NoError(t, err)
	require.True(t, closed)

	modelRef := "MODEL-" + uuid.NewString()
	model, err := tRepos.EntityTemplates.Create(ctx, source.ID, EntityTemplateCreate{
		Name: "000 Closed model", DefaultModelNumber: &modelRef,
		Fields: []TemplateField{{Name: "Produit Fermé", Type: "text", TextValue: "Oui"}},
	})
	require.NoError(t, err)
	closed, err = tRepos.Entities.IsClosedProduct(ctx, EntityOut{ModelNumber: modelRef})
	require.NoError(t, err)
	require.True(t, closed)

	for _, test := range []struct {
		gid uuid.UUID
		id  *uuid.UUID
	}{
		{source.ID, &sourceID},
		{existing.ID, &existingID},
		{future.ID, nil},
	} {
		preview, err := tRepos.Entities.ListClosedProducts(ctx, test.gid, 1, true)
		require.NoError(t, err)
		require.True(t, preview.HasMore)
		require.Empty(t, preview.Items)

		page, err := tRepos.Entities.ListClosedProducts(ctx, test.gid, 1, false)
		require.NoError(t, err)
		require.Contains(t, page.Items, ClosedProductSummary{TemplateID: &model.ID, Name: model.Name, ModelNumber: modelRef})
		var matches []ClosedProductSummary
		for _, product := range page.Items {
			if product.ModelNumber == reference {
				matches = append(matches, product)
			}
		}
		require.Equal(t, []ClosedProductSummary{{
			ID: test.id, Name: "000 Shared closed product", ModelNumber: reference,
		}}, matches)
	}
}
