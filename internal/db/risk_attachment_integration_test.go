package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestRiskAttachments(t *testing.T) {
	f := newRiskFixture(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	f.risks.Storage = store
	admin := f.member("team_user", "team_id", f.team, "ADMIN")
	member := f.member("team_user", "team_id", f.team, "MEMBER")
	stranger := f.member("team_user", "team_id", f.soloTeam, "MEMBER")
	scope := thunderdome.RiskScope{TeamID: f.team}
	risk, err := f.risks.CreateRisk(ctx, scope, riskAdmin(admin), riskInput("Vendor", 3, 3))
	require.NoError(t, err)
	file := thunderdome.ItemAttachmentFile{Name: "plan.txt", ContentType: "text/plain", Data: []byte("the plan")}

	viewer := thunderdome.RiskActor{UserID: member}
	_, err = f.risks.CreateRiskAttachment(ctx, scope, viewer, risk.ID, file, 100)
	assert.ErrorIs(t, err, thunderdome.ErrRiskForbidden, "only those who may change the risk")
	assert.Zero(t, filesIn(t, dir))

	added, err := f.risks.CreateRiskAttachment(ctx, scope, riskAdmin(admin), risk.ID, file, 10)
	require.NoError(t, err)
	assert.Equal(t, "plan.txt", added.Name)
	assert.EqualValues(t, 8, added.Size)

	_, err = f.risks.CreateRiskAttachment(ctx, scope, riskAdmin(admin), risk.ID, file, 10)
	assert.ErrorIs(t, err, thunderdome.ErrAttachmentQuotaReached)
	assert.Equal(t, 1, filesIn(t, dir), "the refused file isn't kept")

	list, err := f.risks.ListRiskAttachments(ctx, scope, viewer, risk.ID)
	require.NoError(t, err)
	require.Len(t, list.Attachments, 1)
	assert.EqualValues(t, 8, list.UsedBytes)
	assert.False(t, list.CanUpload)

	_, data, err := f.risks.GetRiskAttachment(ctx, scope, riskWriter(member), risk.ID, added.ID)
	require.NoError(t, err)
	assert.Equal(t, "the plan", string(data))
	_, _, err = f.risks.GetRiskAttachment(ctx, thunderdome.RiskScope{TeamID: f.soloTeam}, riskWriter(stranger),
		risk.ID, added.ID)
	assert.ErrorIs(t, err, thunderdome.ErrRiskNotFound, "only through a register holding the risk")

	assert.ErrorIs(t, f.risks.DeleteRiskAttachment(ctx, scope, viewer, risk.ID, added.ID),
		thunderdome.ErrRiskForbidden)

	// deleting the risk leaves its files to the sweep
	require.NoError(t, f.risks.DeleteRisk(ctx, scope, riskAdmin(admin), risk.ID))
	sweeper := &storage.Sweeper{DB: f.db.DB, Store: store, Logger: f.db.Logger, Grace: time.Nanosecond}
	_, err = sweeper.Sweep(ctx)
	require.NoError(t, err)
	assert.Zero(t, filesIn(t, dir))
}
