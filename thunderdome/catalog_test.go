package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCatalogServiceInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input CatalogServiceInput
		check func(*testing.T, CatalogServiceInput)
		err   error
	}{
		{name: "tidies and defaults", input: CatalogServiceInput{Name: "  Billing ", Description: " pays "},
			check: func(t *testing.T, i CatalogServiceInput) {
				assert.Equal(t, "Billing", i.Name)
				assert.Equal(t, "pays", i.Description)
				assert.Equal(t, CatalogLifecycleExperimental, i.Lifecycle)
			}},
		{name: "labels are lowercase and once", input: CatalogServiceInput{Name: "a", Labels: []string{" Go ", "go", "", "Edge"}},
			check: func(t *testing.T, i CatalogServiceInput) { assert.Equal(t, []string{"go", "edge"}, i.Labels) }},
		{name: "dependencies are once", input: CatalogServiceInput{Name: "a", DependsOn: []string{"x", "x", ""}},
			check: func(t *testing.T, i CatalogServiceInput) { assert.Equal(t, []string{"x"}, i.DependsOn) }},
		{name: "a link has a default kind", input: CatalogServiceInput{Name: "a",
			Links: []CatalogLink{{Name: " Docs ", URL: " http://example.com/a "}}},
			check: func(t *testing.T, i CatalogServiceInput) {
				assert.Equal(t, []CatalogLink{{Kind: CatalogLinkOther, Name: "Docs", URL: "http://example.com/a"}}, i.Links)
			}},
		{name: "needs a name", input: CatalogServiceInput{Name: " "}, err: ErrCatalogServiceInvalid},
		{name: "name too long", input: CatalogServiceInput{Name: strings.Repeat("a", 101)}, err: ErrCatalogServiceInvalid},
		{name: "description too long", input: CatalogServiceInput{Name: "a", Description: strings.Repeat("a", 2001)},
			err: ErrCatalogServiceInvalid},
		{name: "unknown lifecycle", input: CatalogServiceInput{Name: "a", Lifecycle: "sleeping"}, err: ErrCatalogServiceInvalid},
		{name: "tier too high", input: CatalogServiceInput{Name: "a", Tier: 5}, err: ErrCatalogServiceInvalid},
		{name: "tier below none", input: CatalogServiceInput{Name: "a", Tier: -1}, err: ErrCatalogServiceInvalid},
		{name: "label too long", input: CatalogServiceInput{Name: "a", Labels: []string{strings.Repeat("a", 31)}},
			err: ErrCatalogServiceInvalid},
		{name: "too many labels", input: CatalogServiceInput{Name: "a", Labels: func() []string {
			labels := make([]string, 0, 21)
			for i := range 21 {
				labels = append(labels, strings.Repeat("l", i+1))
			}
			return labels
		}()}, err: ErrCatalogServiceInvalid},
		{name: "unknown link kind", input: CatalogServiceInput{Name: "a",
			Links: []CatalogLink{{Kind: "video", Name: "x", URL: "https://example.com"}}}, err: ErrCatalogServiceInvalid},
		{name: "link needs a name", input: CatalogServiceInput{Name: "a",
			Links: []CatalogLink{{Name: " ", URL: "https://example.com"}}}, err: ErrCatalogServiceInvalid},
		{name: "link without a host", input: CatalogServiceInput{Name: "a",
			Links: []CatalogLink{{Name: "x", URL: "https:///path"}}}, err: ErrCatalogServiceInvalid},
		{name: "too many dependencies", input: CatalogServiceInput{Name: "a", DependsOn: func() []string {
			ids := make([]string, 0, 51)
			for i := range 51 {
				ids = append(ids, strings.Repeat("x", i+1))
			}
			return ids
		}()}, err: ErrCatalogServiceInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			tt.check(t, tt.input)
		})
	}
}

func TestCatalogLinkAddresses(t *testing.T) {
	for address, valid := range map[string]bool{
		"https://example.com":                  true,
		"http://example.com/a?b=c#d":           true,
		"HTTPS://EXAMPLE.COM":                  true,
		"javascript:alert(1)":                  false,
		"data:text/html,<script>":              false,
		"//example.com":                        false,
		"ftp://example.com":                    false,
		"mailto:a@example.com":                 false,
		"example.com":                          false,
		"":                                     false,
		"https://" + strings.Repeat("a", 2000): false,
	} {
		assert.Equal(t, valid, validCatalogURL(address), address)
	}
}

func TestCatalogFilterNormalize(t *testing.T) {
	filter := CatalogFilter{Text: "  api ", Label: " Edge ", Tier: 2, Lifecycle: CatalogLifecycleProduction}
	require.NoError(t, filter.Normalize())
	assert.Equal(t, CatalogFilter{Text: "api", Label: "edge", Tier: 2, Lifecycle: CatalogLifecycleProduction}, filter)

	for _, bad := range []CatalogFilter{{Tier: 5}, {Tier: -1}, {Lifecycle: "sleeping"}, {Text: strings.Repeat("a", 101)}} {
		assert.ErrorIs(t, bad.Normalize(), ErrCatalogServiceInvalid)
	}
}
