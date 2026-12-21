package orgscim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// synced returns what the identity provider keeps of a member, nothing kept being the zero value
func (d *Service) synced(ctx context.Context, orgID string, userID string) (thunderdome.SCIMSyncedFields, error) {
	fields, err := d.SyncedFields(ctx, orgID, userID)
	if err != nil || len(fields) == 0 {
		return thunderdome.SCIMSyncedFields{}, err
	}

	return *fields[0], nil
}

// RefuseTitleChange returns ErrSCIMManagedField when the provider keeps another title for the member
func (d *Service) RefuseTitleChange(ctx context.Context, orgID string, userID string, title string) error {
	f, err := d.synced(ctx, orgID, userID)
	if err != nil {
		return err
	}
	if f.Title != "" && f.Title != title {
		return thunderdome.ErrSCIMManagedField
	}

	return nil
}

// RefuseDepartmentRemove returns ErrSCIMManagedField when the provider keeps the member in the department
func (d *Service) RefuseDepartmentRemove(ctx context.Context, orgID string, departmentID string, userID string) error {
	f, err := d.synced(ctx, orgID, userID)
	if err != nil {
		return err
	}
	if f.DepartmentID != "" && f.DepartmentID == departmentID {
		return thunderdome.ErrSCIMManagedField
	}

	return nil
}

// RefusePrimaryLead returns ErrSCIMManagedField when the provider keeps another primary lead for one of the members
func (d *Service) RefusePrimaryLead(ctx context.Context, orgID string, userIDs []string, leadID string) error {
	for _, userID := range userIDs {
		f, err := d.synced(ctx, orgID, userID)
		if err != nil {
			return err
		}
		if f.LeadID != "" && f.LeadID != leadID {
			return thunderdome.ErrSCIMManagedField
		}
	}

	return nil
}

// link returns who a reporting line in place is between
func (d *Service) link(ctx context.Context, orgID string, linkID string) (userID string, leadID string,
	primary bool, err error) {
	err = d.DB.QueryRowContext(ctx,
		`SELECT user_id, lead_id, is_primary FROM thunderdome.organization_reporting_link
			WHERE organization_id = $1 AND id = $2 AND ended_at IS NULL`, orgID, linkID,
	).Scan(&userID, &leadID, &primary)
	// a line that isn't there is left to the change itself to refuse
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	} else if err != nil {
		return "", "", false, fmt.Errorf("scim reporting line query error: %w", err)
	}

	return userID, leadID, primary, nil
}

// RefuseLinkEnd returns ErrSCIMManagedField for the primary reporting line the provider keeps
func (d *Service) RefuseLinkEnd(ctx context.Context, orgID string, linkID string) error {
	userID, leadID, primary, err := d.link(ctx, orgID, linkID)
	if err != nil || !primary {
		return err
	}
	f, err := d.synced(ctx, orgID, userID)
	if err != nil {
		return err
	}
	if f.LeadID == leadID {
		return thunderdome.ErrSCIMManagedField
	}

	return nil
}

// RefuseLinkPrimary returns ErrSCIMManagedField for making another line primary than the one the provider keeps
func (d *Service) RefuseLinkPrimary(ctx context.Context, orgID string, linkID string) error {
	userID, leadID, _, err := d.link(ctx, orgID, linkID)
	if err != nil || userID == "" {
		return err
	}

	return d.RefusePrimaryLead(ctx, orgID, []string{userID}, leadID)
}
