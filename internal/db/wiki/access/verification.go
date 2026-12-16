package access

import (
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// VerificationStatus is the SQL that says whether a page is unverified, verified, expiring or expired, for the pages
// called alias. A verification that ends today is still one.
func VerificationStatus(alias string) string {
	return fmt.Sprintf(`CASE WHEN %[1]s.verified_at IS NULL THEN 'unverified'
		WHEN %[1]s.verified_until IS NULL THEN 'verified'
		WHEN %[1]s.verified_until < CURRENT_DATE THEN 'expired'
		WHEN %[1]s.verified_until <= CURRENT_DATE + %[2]d THEN 'expiring'
		ELSE 'verified' END`, alias, thunderdome.WikiVerifySoonDays)
}
