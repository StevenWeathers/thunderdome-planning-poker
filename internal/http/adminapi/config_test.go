package adminapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestHandleGetInstanceConfig(t *testing.T) {
	s := systemService()
	s.Config.Settings = []*thunderdome.ConfigSection{{
		Key:      thunderdome.ConfigSectionFeatures,
		Settings: []*thunderdome.ConfigSetting{{Name: "feature.wiki", Value: true, InactiveReason: thunderdome.ConfigNeedsSMTP}},
	}}

	rec := serveSystem(s.handleGetInstanceConfig(), http.MethodGet)

	require.Equal(t, http.StatusOK, rec.Code)
	var body struct {
		Data json.RawMessage `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.JSONEq(t, `[{"key":"features","settings":[{"name":"feature.wiki","value":true,"inactiveReason":"smtp_disabled"}]}]`,
		string(body.Data))
}
