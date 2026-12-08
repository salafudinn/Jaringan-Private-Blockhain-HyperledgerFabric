package validate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	// AllowedOrgs lists valid MSP identities in the consortium network.
	AllowedOrgs = []string{"Org1MSP", "Org2MSP", "Org3MSP"}
	// AllowedUpdateStatuses lists valid lifecycle transitions for UpdateStatus.
	AllowedUpdateStatuses = []string{"IN_TRANSIT", "DELIVERED", "VERIFIED", "QUARANTINED"}
	// AllowedQueryStatuses includes CREATED for read-side filtering.
	AllowedQueryStatuses = []string{"CREATED", "IN_TRANSIT", "DELIVERED", "VERIFIED", "QUARANTINED"}

	itemIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,63}$`)
	skuPattern    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{1,63}$`)
	cidV0Pattern  = regexp.MustCompile(`^Qm[1-9A-HJ-NP-Za-km-z]{44}$`)
	cidV1Pattern  = regexp.MustCompile(`^bafy[a-z2-7]{20,100}$`)
)

// ValidationError identifies invalid client-supplied fields cleanly.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func newValidationError(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}

// ItemID validates item identifiers to prevent path traversal and selector injection.
func ItemID(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if !itemIDPattern.MatchString(v) {
		return "", newValidationError("itemId", "must be 2-64 alphanumeric characters (._- allowed)")
	}
	return v, nil
}

// SKU validates stock-keeping unit strings.
func SKU(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if !skuPattern.MatchString(v) {
		return "", newValidationError("sku", "must be 2-64 alphanumeric characters (._- allowed)")
	}
	return v, nil
}

// SafeText trims and checks printable text fields against length and control-character rules.
func SafeText(field, raw string, minLen, maxLen int) (string, error) {
	v := strings.TrimSpace(raw)
	if len(v) < minLen || len(v) > maxLen {
		return "", newValidationError(field, fmt.Sprintf("must be between %d and %d characters", minLen, maxLen))
	}
	for _, r := range v {
		if unicode.IsControl(r) {
			return "", newValidationError(field, "contains disallowed control characters")
		}
	}
	return v, nil
}

// Quantity parses and checks positive item quantities.
func Quantity(raw string) (int, error) {
	v := strings.TrimSpace(raw)
	qty, err := strconv.Atoi(v)
	if err != nil || qty <= 0 || qty > 1_000_000_000 {
		return 0, newValidationError("quantity", "must be a positive integer between 1 and 1000000000")
	}
	return qty, nil
}

// OrgMSP checks that the target or actor organization is a recognized consortium MSP.
func OrgMSP(field, raw string) (string, error) {
	v := strings.TrimSpace(raw)
	for _, org := range AllowedOrgs {
		if v == org {
			return v, nil
		}
	}
	return "", newValidationError(field, "must be one of Org1MSP, Org2MSP, Org3MSP")
}

// Status validates item status values against the strict whitelist to block selector injection.
func Status(raw string, allowCreated bool) (string, error) {
	v := strings.TrimSpace(raw)
	list := AllowedUpdateStatuses
	if allowCreated {
		list = AllowedQueryStatuses
	}
	for _, s := range list {
		if v == s {
			return v, nil
		}
	}
	return "", newValidationError("status", fmt.Sprintf("must be one of: %s", strings.Join(list, ", ")))
}

// IPFSCID validates CIDv0 and CIDv1 strings before passing them to the IPFS HTTP API.
func IPFSCID(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if !cidV0Pattern.MatchString(v) && !cidV1Pattern.MatchString(v) {
		return "", newValidationError("cid", "invalid IPFS CID format")
	}
	return v, nil
}
