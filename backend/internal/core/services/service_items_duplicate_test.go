package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hay-kot/homebox/backend/internal/data/repo"
	"github.com/hay-kot/homebox/backend/internal/data/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestItemService_Duplicate(t *testing.T) {
	ctx := context.Background()

	loc, err := tRepos.Locations.Create(ctx, tGroup.ID, repo.LocationCreate{
		Name:        "duplicate-location",
		Description: "test",
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Locations.DeleteByGroup(ctx, tGroup.ID, loc.ID)
	})

	label, err := tRepos.Labels.Create(ctx, tGroup.ID, repo.LabelCreate{
		Name:        "duplicate-label",
		Description: "test",
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Labels.DeleteByGroup(ctx, tGroup.ID, label.ID)
	})

	parent, err := tSvc.Items.Create(tCtx, repo.ItemCreate{
		Name:        "duplicate-parent",
		Description: "parent",
		LocationID:  loc.ID,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(ctx, parent.ID)
	})

	source, err := tSvc.Items.Create(tCtx, repo.ItemCreate{
		Name:        "duplicate-source",
		Description: "source-description",
		LocationID:  loc.ID,
		LabelIDs:    []uuid.UUID{label.ID},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(ctx, source.ID)
	})

	updatedSource, err := tRepos.Items.UpdateByGroup(ctx, tGroup.ID, repo.ItemUpdate{
		ID:               source.ID,
		Name:             source.Name,
		Description:      source.Description,
		Quantity:         7,
		Insured:          true,
		Archived:         true,
		AssetID:          source.AssetID,
		LocationID:       loc.ID,
		LabelIDs:         []uuid.UUID{label.ID},
		SerialNumber:     "SN-123",
		ModelNumber:      "MODEL-1",
		Manufacturer:     "Acme",
		LifetimeWarranty: true,
		WarrantyExpires:  types.DateFromTime(time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)),
		WarrantyDetails:  "warranty-details",
		PurchaseTime:     types.DateFromTime(time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)),
		PurchaseFrom:     "Some Shop",
		PurchasePrice:    123.45,
		OriginalPrice:    200,
		SetPrice:         150,
		SoldTime:         types.DateFromTime(time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)),
		SoldTo:           "Someone",
		SoldPrice:        99.5,
		SoldNotes:        "sold-notes",
		Notes:            "some notes",
		ParentID:         parent.ID,
		Fields: []repo.ItemField{
			{Type: "text", Name: "color", TextValue: "red"},
			{Type: "number", Name: "weight", NumberValue: 42},
			{Type: "boolean", Name: "broken", BooleanValue: true},
		},
	})
	require.NoError(t, err)
	require.Len(t, updatedSource.Fields, 3)

	_, err = tSvc.Items.AttachmentAdd(tCtx, source.ID, "note.txt", "attachment", strings.NewReader("hello"))
	require.NoError(t, err)

	_, err = tRepos.MaintEntry.Create(ctx, source.ID, repo.MaintenanceEntryCreate{
		Name:          "cleaned",
		CompletedDate: types.DateFromTime(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)),
	})
	require.NoError(t, err)

	highestBefore, err := tRepos.Items.GetHighestAssetID(ctx, tGroup.ID)
	require.NoError(t, err)

	duplicate, err := tSvc.Items.Duplicate(tCtx, source.ID)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(ctx, duplicate.ID)
	})

	assert.NotEqual(t, source.ID, duplicate.ID)
	assert.NotEqual(t, updatedSource.UpdatedAt, duplicate.UpdatedAt)
	assert.Equal(t, highestBefore.Int()+1, duplicate.AssetID.Int())

	// Reusable information is copied.
	assert.Equal(t, source.Name, duplicate.Name)
	assert.Equal(t, source.Description, duplicate.Description)
	assert.Equal(t, 7, duplicate.Quantity)
	assert.Equal(t, "MODEL-1", duplicate.ModelNumber)
	assert.Equal(t, "Acme", duplicate.Manufacturer)
	assert.Equal(t, "some notes", duplicate.Notes)
	assert.Equal(t, "Some Shop", duplicate.PurchaseFrom)
	assert.InDelta(t, 123.45, duplicate.PurchasePrice, 1e-9)
	assert.InDelta(t, 200.0, duplicate.OriginalPrice, 1e-9)
	assert.InDelta(t, 150.0, duplicate.SetPrice, 1e-9)
	require.NotNil(t, duplicate.Location)
	assert.Equal(t, loc.ID, duplicate.Location.ID)
	require.Len(t, duplicate.Labels, 1)
	assert.Equal(t, label.ID, duplicate.Labels[0].ID)
	require.Len(t, duplicate.Fields, 3)
	assert.Equal(t, updatedSource.Fields[0].Name, duplicate.Fields[0].Name)
	assert.Equal(t, updatedSource.Fields[0].TextValue, duplicate.Fields[0].TextValue)
	assert.Equal(t, updatedSource.Fields[1].NumberValue, duplicate.Fields[1].NumberValue)
	assert.Equal(t, updatedSource.Fields[2].BooleanValue, duplicate.Fields[2].BooleanValue)
	assert.NotEqual(t, updatedSource.Fields[0].ID, duplicate.Fields[0].ID)

	// Fields that must not be copied keep their new-item defaults.
	assert.Empty(t, duplicate.SerialNumber)
	assert.False(t, duplicate.Insured)
	assert.False(t, duplicate.Archived)
	assert.False(t, duplicate.LifetimeWarranty)
	assert.Empty(t, duplicate.WarrantyDetails)
	assert.Empty(t, duplicate.WarrantyExpires.String())
	assert.Empty(t, duplicate.PurchaseTime.String())
	assert.Empty(t, duplicate.SoldTime.String())
	assert.Empty(t, duplicate.SoldTo)
	assert.InDelta(t, 0.0, duplicate.SoldPrice, 1e-9)
	assert.Empty(t, duplicate.SoldNotes)
	assert.Nil(t, duplicate.Parent)
	assert.Empty(t, duplicate.Attachments)

	log, err := tRepos.MaintEntry.GetLog(ctx, tGroup.ID, duplicate.ID, repo.MaintenanceLogQuery{})
	require.NoError(t, err)
	assert.Empty(t, log.Entries)

	// The source item is untouched.
	reloadedSource, err := tRepos.Items.GetOneByGroup(ctx, tGroup.ID, source.ID)
	require.NoError(t, err)
	assert.Equal(t, updatedSource.UpdatedAt, reloadedSource.UpdatedAt)
	assert.Equal(t, "SN-123", reloadedSource.SerialNumber)
	assert.True(t, reloadedSource.Insured)
	assert.True(t, reloadedSource.Archived)
	assert.True(t, reloadedSource.LifetimeWarranty)
	assert.Equal(t, "warranty-details", reloadedSource.WarrantyDetails)
	assert.Equal(t, "2026-12-06", reloadedSource.PurchaseTime.String())
	assert.Equal(t, "2026-12-10", reloadedSource.SoldTime.String())
	assert.Equal(t, "Someone", reloadedSource.SoldTo)
	assert.InDelta(t, 99.5, reloadedSource.SoldPrice, 1e-9)
	assert.Equal(t, "sold-notes", reloadedSource.SoldNotes)
	require.NotNil(t, reloadedSource.Parent)
	assert.Equal(t, parent.ID, reloadedSource.Parent.ID)
	assert.Len(t, reloadedSource.Attachments, 1)
}

func TestItemService_DuplicateNotFound(t *testing.T) {
	_, err := tSvc.Items.Duplicate(tCtx, uuid.New())
	require.Error(t, err)
}
