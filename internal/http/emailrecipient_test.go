package http

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type googleAccountStub struct {
	AuthDataSvc
	google string
}

func (s googleAccountStub) HasGoogleAccount(_ context.Context, email string) (bool, error) {
	return email == s.google, nil
}

func TestInviteEmail(t *testing.T) {
	tests := []struct {
		name   string
		oidc   bool
		google string
		want   string
	}{
		{name: "matches how accounts are stored", want: "obrien@example.com"},
		{name: "OIDC accounts keep the address", oidc: true, want: "o'brien@example.com"},
		{name: "Google accounts keep the address", google: "o'brien@example.com", want: "o'brien@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				Config:      &Config{OIDCAuth: AuthProvider{Enabled: tt.oidc}},
				AuthDataSvc: googleAccountStub{google: tt.google},
			}

			got, err := s.inviteEmail(context.Background(), "O'Brien@example.com")

			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
