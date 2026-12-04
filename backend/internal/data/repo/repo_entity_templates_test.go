package repo

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func templateFactory() EntityTemplateCreate {
	return EntityTemplateCreate{
		Name:                    fk.Str(10),
		Description:             fk.Str(100),
		Notes:                   fk.Str(50),
		DefaultQuantity:         lo.ToPtr(1.0),
		DefaultInsured:          false,
		DefaultName:             lo.ToPtr(fk.Str(20)),
		DefaultDescription:      lo.ToPtr(fk.Str(50)),
		DefaultManufacturer:     lo.ToPtr(fk.Str(15)),
		DefaultModelNumber:      lo.ToPtr(fk.Str(10)),
		DefaultLifetimeWarranty: false,
		DefaultWarrantyDetails:  lo.ToPtr(""),
		IncludeWarrantyFields:   false,
		IncludePurchaseFields:   false,
		IncludeSoldFields:       false,
		Fields:                  []TemplateField{},
	}
}

func TestEntityTemplatesRepository_Create(t *testing.T) {
	data := templateFactory()

	result, err := tRepos.EntityTemplates.Create(context.Background(), tGroup.ID, data)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, result.ID)
	assert.Equal(t, data.Name, result.Name)
	assert.Equal(t, data.Description, result.Description)

	// Cleanup
	err = tRepos.EntityTemplates.Delete(context.Background(), tGroup.ID, result.ID)
	require.NoError(t, err)
}

func TestEntityTemplatesRepository_GetAll(t *testing.T) {
	data := templateFactory()

	created, err := tRepos.EntityTemplates.Create(context.Background(), tGroup.ID, data)
	require.NoError(t, err)

	results, err := tRepos.EntityTemplates.GetAll(context.Background(), tGroup.ID)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(results), 1)

	found := false
	for _, r := range results {
		if r.ID == created.ID {
			found = true
			assert.Equal(t, data.Name, r.Name)
			assert.Equal(t, *data.DefaultModelNumber, r.DefaultModelNumber)
		}
	}
	assert.True(t, found)

	// Cleanup
	err = tRepos.EntityTemplates.Delete(context.Background(), tGroup.ID, created.ID)
	require.NoError(t, err)
}

func TestEntityTemplatesRepository_GetOne(t *testing.T) {
	data := templateFactory()

	created, err := tRepos.EntityTemplates.Create(context.Background(), tGroup.ID, data)
	require.NoError(t, err)

	result, err := tRepos.EntityTemplates.GetOne(context.Background(), tGroup.ID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, result.ID)
	assert.Equal(t, data.Name, result.Name)
	assert.Equal(t, data.Description, result.Description)

	// Cleanup
	err = tRepos.EntityTemplates.Delete(context.Background(), tGroup.ID, created.ID)
	require.NoError(t, err)
}

func TestEntityTemplatesRepository_Update(t *testing.T) {
	data := templateFactory()

	created, err := tRepos.EntityTemplates.Create(context.Background(), tGroup.ID, data)
	require.NoError(t, err)

	updateData := EntityTemplateUpdate{
		ID:          created.ID,
		Name:        fk.Str(10),
		Description: fk.Str(100),
		Notes:       fk.Str(50),
	}

	result, err := tRepos.EntityTemplates.Update(context.Background(), tGroup.ID, updateData)
	require.NoError(t, err)
	assert.Equal(t, created.ID, result.ID)
	assert.Equal(t, updateData.Name, result.Name)
	assert.Equal(t, updateData.Description, result.Description)

	// Cleanup
	err = tRepos.EntityTemplates.Delete(context.Background(), tGroup.ID, created.ID)
	require.NoError(t, err)
}

func TestEntityTemplatesRepository_Delete(t *testing.T) {
	data := templateFactory()

	created, err := tRepos.EntityTemplates.Create(context.Background(), tGroup.ID, data)
	require.NoError(t, err)

	err = tRepos.EntityTemplates.Delete(context.Background(), tGroup.ID, created.ID)
	require.NoError(t, err)

	_, err = tRepos.EntityTemplates.GetOne(context.Background(), tGroup.ID, created.ID)
	require.Error(t, err)
}

func TestEntityTemplatesRepository_UpdateFamilyIsAtomic(t *testing.T) {
	ctx := context.Background()
	data := templateFactory()
	data.Family = "Original"
	first, err := tRepos.EntityTemplates.Create(ctx, tGroup.ID, data)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tRepos.EntityTemplates.Delete(ctx, tGroup.ID, first.ID) })
	data.Name = fk.Str(10)
	second, err := tRepos.EntityTemplates.Create(ctx, tGroup.ID, data)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tRepos.EntityTemplates.Delete(ctx, tGroup.ID, second.ID) })

	updated, err := tRepos.EntityTemplates.UpdateFamily(ctx, tGroup.ID, []uuid.UUID{first.ID, uuid.New()}, "")
	require.NoError(t, err)
	require.False(t, updated)
	model, err := tRepos.EntityTemplates.GetOne(ctx, tGroup.ID, first.ID)
	require.NoError(t, err)
	require.Equal(t, "Original", model.Family)

	updated, err = tRepos.EntityTemplates.UpdateFamily(ctx, tGroup.ID, []uuid.UUID{first.ID, second.ID}, "")
	require.NoError(t, err)
	require.True(t, updated)
	for _, original := range []EntityTemplateOut{first, second} {
		model, err := tRepos.EntityTemplates.GetOne(ctx, tGroup.ID, original.ID)
		require.NoError(t, err)
		assert.Empty(t, model.Family)
		assert.Equal(t, original.Name, model.Name)
		assert.Equal(t, original.DefaultModelNumber, model.DefaultModelNumber)
	}
}

func TestUpdateTemplateSynchronizesInventoryNames(t *testing.T) {
	ctx := context.Background()
	ref := "SYNC-" + uuid.NewString()
	oldName := "BAC BIODEGRADABLE"
	name := "BAC BIODEGRADABLE STANDARD"
	model, err := tRepos.EntityTemplates.Create(ctx, tGroup.ID, EntityTemplateCreate{
		Name: oldName, DefaultName: &oldName, DefaultModelNumber: &ref,
	})
	require.NoError(t, err)

	itemType := useItemEntityType(t)
	locationType := useContainerEntityType(t)
	location, err := tRepos.Entities.Create(ctx, tGroup.ID, EntityCreate{Name: "Stock", EntityTypeID: locationType.ID})
	require.NoError(t, err)
	item, err := tRepos.Entities.Create(ctx, tGroup.ID, EntityCreate{
		Name: oldName, ModelNumber: ref, ParentID: location.ID, Quantity: 12, EntityTypeID: itemType.ID,
	})
	require.NoError(t, err)
	unrelated, err := tRepos.Entities.Create(ctx, tGroup.ID, EntityCreate{Name: oldName, EntityTypeID: itemType.ID})
	require.NoError(t, err)

	updated, err := tRepos.EntityTemplates.Update(ctx, tGroup.ID, EntityTemplateUpdate{
		ID: model.ID, Name: name, DefaultName: &oldName, DefaultModelNumber: &ref,
	})
	require.NoError(t, err)
	require.Equal(t, name, updated.DefaultName)
	stock, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, item.ID)
	require.NoError(t, err)
	require.Equal(t, name, stock.Name)
	require.Equal(t, float64(12), stock.Quantity)
	require.NotNil(t, stock.Parent)
	require.Equal(t, location.ID, stock.Parent.ID)
	other, err := tRepos.Entities.GetOneByGroup(ctx, tGroup.ID, unrelated.ID)
	require.NoError(t, err)
	require.Equal(t, oldName, other.Name)
}

func TestUpdateTemplateFromAnotherCollection(t *testing.T) {
	ctx := context.Background()
	other, err := tRepos.Groups.GroupCreate(ctx, "HELIOS-"+uuid.NewString(), uuid.Nil)
	require.NoError(t, err)
	id := useContainerEntityType(t).ID
	location, err := tRepos.Entities.Create(ctx, tGroup.ID, EntityCreate{Name: "Default", EntityTypeID: id})
	require.NoError(t, err)
	ref := "SHARED-" + uuid.NewString()
	model, err := tRepos.EntityTemplates.Create(ctx, tGroup.ID, EntityTemplateCreate{
		Name: "Original", DefaultLocationID: location.ID, DefaultModelNumber: &ref,
	})
	require.NoError(t, err)

	itemType, err := tRepos.EntityTypes.GetDefault(ctx, other.ID, false)
	require.NoError(t, err)
	item, err := tRepos.Entities.Create(ctx, other.ID, EntityCreate{
		Name: "Original", ModelNumber: ref, EntityTypeID: itemType.ID,
	})
	require.NoError(t, err)

	request := EntityTemplateUpdate{
		ID: model.ID, Name: "Renamed", DefaultLocationID: location.ID, DefaultModelNumber: &ref,
	}
	_, err = tRepos.EntityTemplates.Update(ctx, other.ID, request)
	require.Error(t, err)

	updated, err := tRepos.EntityTemplates.UpdateShared(ctx, other.ID, request)
	require.NoError(t, err)
	require.Equal(t, "Renamed", updated.Name)
	require.NotNil(t, updated.DefaultLocation)
	require.Equal(t, location.ID, updated.DefaultLocation.ID)
	updatedItem, err := tRepos.Entities.GetOneByGroup(ctx, other.ID, item.ID)
	require.NoError(t, err)
	require.Equal(t, "Renamed", updatedItem.Name)
}
