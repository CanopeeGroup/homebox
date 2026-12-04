package repo

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services/reporting/eventbus"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/entity"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/entitytemplate"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/entitytype"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/group"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/tag"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/templatefield"
)

type EntityTemplatesRepository struct {
	db  *ent.Client
	bus *eventbus.EventBus
}

type (
	TemplateField struct {
		ID           *uuid.UUID `json:"id,omitempty"`
		Type         string     `json:"type"`
		Name         string     `json:"name"`
		TextValue    string     `json:"textValue"`
		NumberValue  int        `json:"numberValue"`
		BooleanValue bool       `json:"booleanValue"`
		TimeValue    time.Time  `json:"timeValue"`
	}

	TemplateTagSummary struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}

	TemplateLocationSummary struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}

	EntityTemplateCreate struct {
		Family string `json:"HB.family" validate:"max=255"`
		DefaultQuantity        *float64     `json:"defaultQuantity,omitempty" extensions:"x-nullable"`
		DefaultName            *string      `json:"defaultName,omitempty" validate:"omitempty,max=255" extensions:"x-nullable"`
		DefaultDescription     *string      `json:"defaultDescription,omitempty" validate:"omitempty,max=1000" extensions:"x-nullable"`
		DefaultManufacturer    *string      `json:"defaultManufacturer,omitempty" validate:"omitempty,max=255" extensions:"x-nullable"`
		DefaultModelNumber     *string      `json:"defaultModelNumber,omitempty" validate:"omitempty,max=255" extensions:"x-nullable"`
		DefaultWarrantyDetails *string      `json:"defaultWarrantyDetails,omitempty" validate:"omitempty,max=1000" extensions:"x-nullable"`
		DefaultTagIDs          *[]uuid.UUID `json:"defaultTagIds,omitempty" extensions:"x-nullable"`
		Name                   string       `json:"name" validate:"required,min=1,max=255"`
		Description            string       `json:"description" validate:"max=1000"`
		Notes                  string       `json:"notes" validate:"max=1000"`
		Fields                 []TemplateField `json:"fields"`
		DefaultLocationID       uuid.UUID `json:"defaultLocationId,omitempty" extensions:"x-nullable"`
		DefaultInsured          bool      `json:"defaultInsured"`
		DefaultLifetimeWarranty bool      `json:"defaultLifetimeWarranty"`
		IncludeWarrantyFields bool `json:"includeWarrantyFields"`
		IncludePurchaseFields bool `json:"includePurchaseFields"`
		IncludeSoldFields     bool `json:"includeSoldFields"`
	}

	EntityTemplateUpdate struct {
		Family *string `json:"HB.family,omitempty" validate:"omitempty,max=255"`
		DefaultQuantity        *float64     `json:"defaultQuantity,omitempty" extensions:"x-nullable"`
		DefaultName            *string      `json:"defaultName,omitempty" validate:"omitempty,max=255" extensions:"x-nullable"`
		DefaultDescription     *string      `json:"defaultDescription,omitempty" validate:"omitempty,max=1000" extensions:"x-nullable"`
		DefaultManufacturer    *string      `json:"defaultManufacturer,omitempty" validate:"omitempty,max=255" extensions:"x-nullable"`
		DefaultModelNumber     *string      `json:"defaultModelNumber,omitempty" validate:"omitempty,max=255" extensions:"x-nullable"`
		DefaultWarrantyDetails *string      `json:"defaultWarrantyDetails,omitempty" validate:"omitempty,max=1000" extensions:"x-nullable"`
		DefaultTagIDs          *[]uuid.UUID `json:"defaultTagIds,omitempty" extensions:"x-nullable"`
		Name                   string       `json:"name" validate:"required,min=1,max=255"`
		Description            string       `json:"description" validate:"max=1000"`
		Notes                  string       `json:"notes" validate:"max=1000"`
		Fields                 []TemplateField `json:"fields"`
		ID                     uuid.UUID       `json:"id"`
		DefaultLocationID       uuid.UUID `json:"defaultLocationId,omitempty" extensions:"x-nullable"`
		DefaultInsured          bool      `json:"defaultInsured"`
		DefaultLifetimeWarranty bool      `json:"defaultLifetimeWarranty"`
		IncludeWarrantyFields bool `json:"includeWarrantyFields"`
		IncludePurchaseFields bool `json:"includePurchaseFields"`
		IncludeSoldFields     bool `json:"includeSoldFields"`
	}

	EntityTemplateSummary struct {
		Family string `json:"HB.family"`
		ID                 uuid.UUID `json:"id"`
		Name               string    `json:"name"`
		Description        string    `json:"description"`
		DefaultModelNumber string    `json:"defaultModelNumber"`
		CreatedAt          time.Time `json:"createdAt"`
		UpdatedAt          time.Time `json:"updatedAt"`
	}

	EntityTemplateOut struct {
		Family string `json:"HB.family"`
		CreatedAt time.Time `json:"createdAt"`
		UpdatedAt time.Time `json:"updatedAt"`
		DefaultLocation        *TemplateLocationSummary `json:"defaultLocation"`
		Name                   string                   `json:"name"`
		Description            string                   `json:"description"`
		Notes                  string                   `json:"notes"`
		DefaultName            string                   `json:"defaultName"`
		DefaultDescription     string                   `json:"defaultDescription"`
		DefaultManufacturer    string                   `json:"defaultManufacturer"`
		DefaultModelNumber     string                   `json:"defaultModelNumber"`
		DefaultWarrantyDetails string                   `json:"defaultWarrantyDetails"`
		DefaultTags            []TemplateTagSummary     `json:"defaultTags"`
		Fields                  []TemplateField          `json:"fields"`
		DefaultQuantity         float64   `json:"defaultQuantity"`
		ID                      uuid.UUID `json:"id"`
		DefaultInsured          bool      `json:"defaultInsured"`
		DefaultLifetimeWarranty bool      `json:"defaultLifetimeWarranty"`
		IncludeWarrantyFields bool `json:"includeWarrantyFields"`
		IncludePurchaseFields bool `json:"includePurchaseFields"`
		IncludeSoldFields     bool `json:"includeSoldFields"`
	}
)

func mapTemplateField(field *ent.TemplateField) TemplateField {
	return TemplateField{ID: lo.ToPtr(field.ID), Type: string(field.Type), Name: field.Name, TextValue: field.TextValue, NumberValue: field.NumberValue, BooleanValue: field.BooleanValue, TimeValue: field.TimeValue}
}

func mapTemplateFieldSlice(fields []*ent.TemplateField) []TemplateField {
	return lo.Map(fields, func(field *ent.TemplateField, _ int) TemplateField { return mapTemplateField(field) })
}

func mapEntityTemplateSummary(template *ent.EntityTemplate) EntityTemplateSummary {
	return EntityTemplateSummary{ID: template.ID, Family: template.Family, Name: template.Name, Description: template.Description, DefaultModelNumber: template.DefaultModelNumber, CreatedAt: template.CreatedAt, UpdatedAt: template.UpdatedAt}
}

func (r *EntityTemplatesRepository) mapTemplateOut(ctx context.Context, template *ent.EntityTemplate) EntityTemplateOut {
	fields := make([]TemplateField, 0)
	if template.Edges.Fields != nil { fields = mapTemplateFieldSlice(template.Edges.Fields) }
	var location *TemplateLocationSummary
	if template.Edges.Location != nil { location = &TemplateLocationSummary{ID: template.Edges.Location.ID, Name: template.Edges.Location.Name} }
	tags := make([]TemplateTagSummary, 0)
	if len(template.DefaultTagIds) > 0 {
		tagEntities, err := r.db.Tag.Query().Where(tag.IDIn(template.DefaultTagIds...)).All(ctx)
		if err == nil { tags = lo.Map(tagEntities, func(l *ent.Tag, _ int) TemplateTagSummary { return TemplateTagSummary{ID: l.ID, Name: l.Name} }) }
	}
	return EntityTemplateOut{ID: template.ID, Family: template.Family, Name: template.Name, Description: template.Description, Notes: template.Notes, CreatedAt: template.CreatedAt, UpdatedAt: template.UpdatedAt, DefaultQuantity: template.DefaultQuantity, DefaultInsured: template.DefaultInsured, DefaultName: template.DefaultName, DefaultDescription: template.DefaultDescription, DefaultManufacturer: template.DefaultManufacturer, DefaultModelNumber: template.DefaultModelNumber, DefaultLifetimeWarranty: template.DefaultLifetimeWarranty, DefaultWarrantyDetails: template.DefaultWarrantyDetails, DefaultLocation: location, DefaultTags: tags, IncludeWarrantyFields: template.IncludeWarrantyFields, IncludePurchaseFields: template.IncludePurchaseFields, IncludeSoldFields: template.IncludeSoldFields, Fields: fields}
}

func (r *EntityTemplatesRepository) publishMutationEvent(gid uuid.UUID) {
	if r.bus != nil { r.bus.Publish(eventbus.EventEntityMutation, eventbus.GroupMutationEvent{GID: gid}) }
}

// GetAll returns the global template catalog. The gid is intentionally kept in the
// signature because callers are collection-scoped, but visibility is global.
func (r *EntityTemplatesRepository) GetAll(ctx context.Context, gid uuid.UUID) ([]EntityTemplateSummary, error) {
	_ = gid
	templates, err := r.db.EntityTemplate.Query().Order(ent.Asc(entitytemplate.FieldName)).All(ctx)
	if err != nil { return nil, err }
	return lo.Map(templates, func(template *ent.EntityTemplate, _ int) EntityTemplateSummary { return mapEntityTemplateSummary(template) }), nil
}

// GetOne permits using a template from any collection. Shared writes require
// explicit authorization from the caller.
func (r *EntityTemplatesRepository) GetOne(ctx context.Context, gid uuid.UUID, id uuid.UUID) (EntityTemplateOut, error) {
	_ = gid
	template, err := r.db.EntityTemplate.Query().Where(entitytemplate.ID(id)).WithFields().WithLocation().Only(ctx)
	if err != nil { return EntityTemplateOut{}, err }
	return r.mapTemplateOut(ctx, template), nil
}

func (r *EntityTemplatesRepository) Create(ctx context.Context, gid uuid.UUID, data EntityTemplateCreate) (EntityTemplateOut, error) {
	if err := assertEntityInGroup(ctx, r.db.Entity, gid, data.DefaultLocationID); err != nil { return EntityTemplateOut{}, err }
	q := r.db.EntityTemplate.Create().SetFamily(strings.TrimSpace(data.Family)).SetName(data.Name).SetDescription(data.Description).SetNotes(data.Notes).SetNillableDefaultQuantity(data.DefaultQuantity).SetDefaultInsured(data.DefaultInsured).SetNillableDefaultName(data.DefaultName).SetNillableDefaultDescription(data.DefaultDescription).SetNillableDefaultManufacturer(data.DefaultManufacturer).SetNillableDefaultModelNumber(data.DefaultModelNumber).SetDefaultLifetimeWarranty(data.DefaultLifetimeWarranty).SetNillableDefaultWarrantyDetails(data.DefaultWarrantyDetails).SetIncludeWarrantyFields(data.IncludeWarrantyFields).SetIncludePurchaseFields(data.IncludePurchaseFields).SetIncludeSoldFields(data.IncludeSoldFields).SetGroupID(gid)
	if data.DefaultLocationID != uuid.Nil { q.SetLocationID(data.DefaultLocationID) }
	if data.DefaultTagIDs != nil && len(*data.DefaultTagIDs) > 0 { q.SetDefaultTagIds(*data.DefaultTagIDs) }
	template, err := q.Save(ctx)
	if err != nil { return EntityTemplateOut{}, err }
	for _, field := range data.Fields {
		_, err = r.db.TemplateField.Create().SetEntityTemplateID(template.ID).SetType(templatefield.Type(field.Type)).SetName(field.Name).SetTextValue(field.TextValue).Save(ctx)
		if err != nil { log.Err(err).Msg("failed to create template field"); return EntityTemplateOut{}, err }
	}
	r.publishMutationEvent(gid)
	return r.GetOne(ctx, gid, template.ID)
}

// UpdateFamily changes only the family of the selected models in the active collection.
func (r *EntityTemplatesRepository) UpdateFamily(ctx context.Context, gid uuid.UUID, ids []uuid.UUID, family string) (bool, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	count, err := tx.EntityTemplate.Update().
		Where(entitytemplate.IDIn(ids...), entitytemplate.HasGroupWith(group.ID(gid))).
		SetFamily(family).
		Save(ctx)
	if err != nil || count != len(ids) {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	r.publishMutationEvent(gid)
	return true, nil
}

func (r *EntityTemplatesRepository) Update(ctx context.Context, gid uuid.UUID, data EntityTemplateUpdate) (EntityTemplateOut, error) {
	return r.update(ctx, gid, data, false)
}

// UpdateShared edits the global catalog from another collection. The API
// authorizes this operation for administrators before calling the repository.
func (r *EntityTemplatesRepository) UpdateShared(ctx context.Context, gid uuid.UUID, data EntityTemplateUpdate) (EntityTemplateOut, error) {
	return r.update(ctx, gid, data, true)
}

func (r *EntityTemplatesRepository) update(ctx context.Context, gid uuid.UUID, data EntityTemplateUpdate, allowShared bool) (EntityTemplateOut, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return EntityTemplateOut{}, err
	}
	defer func() { _ = tx.Rollback() }()

	query := tx.EntityTemplate.Query().Where(entitytemplate.ID(data.ID))
	if allowShared {
		query.WithGroup()
	} else {
		query.Where(entitytemplate.HasGroupWith(group.ID(gid)))
	}
	template, err := query.Only(ctx)
	if err != nil {
		return EntityTemplateOut{}, err
	}
	editCollectionDefaults := !allowShared || (template.Edges.Group != nil && template.Edges.Group.ID == gid)
	if editCollectionDefaults {
		if err := assertEntityInGroup(ctx, tx.Entity, gid, data.DefaultLocationID); err != nil {
			return EntityTemplateOut{}, err
		}
	}
	// The default item name previously followed the model title. Keep them
	// together on a rename unless a distinct default was supplied.
	if data.DefaultName != nil && *data.DefaultName == template.DefaultName && template.DefaultName == template.Name {
		data.DefaultName = &data.Name
	}
	updateQ := template.Update().SetName(data.Name).SetDescription(data.Description).SetNotes(data.Notes).SetNillableDefaultQuantity(data.DefaultQuantity).SetDefaultInsured(data.DefaultInsured).SetNillableDefaultName(data.DefaultName).SetNillableDefaultDescription(data.DefaultDescription).SetNillableDefaultManufacturer(data.DefaultManufacturer).SetNillableDefaultModelNumber(data.DefaultModelNumber).SetDefaultLifetimeWarranty(data.DefaultLifetimeWarranty).SetNillableDefaultWarrantyDetails(data.DefaultWarrantyDetails).SetIncludeWarrantyFields(data.IncludeWarrantyFields).SetIncludePurchaseFields(data.IncludePurchaseFields).SetIncludeSoldFields(data.IncludeSoldFields)
	if data.Family != nil {
		updateQ.SetFamily(strings.TrimSpace(*data.Family))
	}
	if editCollectionDefaults {
		if data.DefaultLocationID != uuid.Nil {
			updateQ.SetLocationID(data.DefaultLocationID)
		} else {
			updateQ.ClearLocation()
		}
		if data.DefaultTagIDs != nil && len(*data.DefaultTagIDs) > 0 {
			updateQ.SetDefaultTagIds(*data.DefaultTagIDs)
		} else {
			updateQ.ClearDefaultTagIds()
		}
	}
	updated, err := updateQ.Save(ctx)
	if err != nil { return EntityTemplateOut{}, err }
	existingFields, err := tx.TemplateField.Query().Where(templatefield.HasEntityTemplateWith(entitytemplate.ID(data.ID))).All(ctx)
	if err != nil { return EntityTemplateOut{}, err }
	updatedFieldIDs := make(map[uuid.UUID]bool)
	for _, field := range data.Fields {
		if field.ID == nil || *field.ID == uuid.Nil {
			_, err = tx.TemplateField.Create().SetEntityTemplateID(data.ID).SetType(templatefield.Type(field.Type)).SetName(field.Name).SetTextValue(field.TextValue).Save(ctx)
			if err != nil { log.Err(err).Msg("failed to create template field"); return EntityTemplateOut{}, err }
		} else {
			updatedFieldIDs[*field.ID] = true
			_, err = tx.TemplateField.Update().Where(templatefield.ID(*field.ID), templatefield.HasEntityTemplateWith(entitytemplate.ID(data.ID))).SetType(templatefield.Type(field.Type)).SetName(field.Name).SetTextValue(field.TextValue).Save(ctx)
			if err != nil { log.Err(err).Msg("failed to update template field"); return EntityTemplateOut{}, err }
		}
	}
	for _, field := range existingFields {
		if !updatedFieldIDs[field.ID] {
			err = tx.TemplateField.DeleteOne(field).Exec(ctx)
			if err != nil { return EntityTemplateOut{}, err }
		}
	}
	if err := syncTemplateItemNames(ctx, tx, gid, template, updated); err != nil {
		return EntityTemplateOut{}, err
	}
	if err := tx.Commit(); err != nil {
		return EntityTemplateOut{}, err
	}
	r.publishMutationEvent(gid)
	return r.GetOne(ctx, gid, template.ID)
}

func syncTemplateItemNames(ctx context.Context, tx *ent.Tx, gid uuid.UUID, previous, updated *ent.EntityTemplate) error {
	ref := normalizedClosedValue(previous.DefaultModelNumber)
	if ref == "" {
		return nil
	}
	// The catalog is shared, so the reference must identify this model uniquely.
	ambiguous, err := tx.EntityTemplate.Query().Where(
		entitytemplate.IDNEQ(updated.ID),
		func(s *sql.Selector) {
			s.Where(normalizedClosedField(s, entitytemplate.FieldDefaultModelNumber, ref))
		},
	).Exist(ctx)
	if err != nil || ambiguous {
		return err
	}

	name := updated.DefaultName
	if strings.TrimSpace(name) == "" {
		name = updated.Name
	}
	ids, err := tx.Entity.Query().Where(
		entity.HasGroupWith(group.ID(gid)),
		entity.HasEntityTypeWith(entitytype.IsLocation(false)),
		entity.NameNEQ(name),
		func(s *sql.Selector) {
			s.Where(normalizedClosedField(s, entity.FieldModelNumber, ref))
		},
	).IDs(ctx)
	if err != nil {
		return fmt.Errorf("find inventory items for model %s: %w", updated.ID, err)
	}

	// Update by ID in batches to stay within SQLite's bound-parameter limit.
	for batch := range slices.Chunk(ids, 500) {
		_, err := tx.Entity.Update().Where(
			entity.IDIn(batch...),
			entity.HasGroupWith(group.ID(gid)),
		).SetName(name).Save(ctx)
		if err != nil {
			return fmt.Errorf("synchronize inventory names for model %s: %w", updated.ID, err)
		}
	}
	return nil
}

func (r *EntityTemplatesRepository) Delete(ctx context.Context, gid uuid.UUID, id uuid.UUID) error {
	_, err := r.db.EntityTemplate.Query().Where(entitytemplate.ID(id), entitytemplate.HasGroupWith(group.ID(gid))).Only(ctx)
	if err != nil { return err }
	err = r.db.EntityTemplate.DeleteOneID(id).Exec(ctx)
	if err != nil { return err }
	r.publishMutationEvent(gid)
	return nil
}
