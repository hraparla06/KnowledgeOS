package artifacts

import (
	"errors"
	"regexp"
)

const MaxBytes = 32 << 20

var (
	tenantPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
	kindPattern   = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)
	digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

type Reference struct {
	TenantID      string `json:"tenant_id"`
	Kind          string `json:"kind"`
	SchemaVersion int    `json:"schema_version"`
	SHA256        string `json:"sha256"`
	Size          int64  `json:"size"`
}

func (ref Reference) Key(tenant string) (string, error) {
	if ref.TenantID != tenant {
		return "", errors.New("artifact tenant mismatch")
	}
	if !tenantPattern.MatchString(ref.TenantID) || !kindPattern.MatchString(ref.Kind) ||
		ref.SchemaVersion != 1 || !digestPattern.MatchString(ref.SHA256) || ref.Size < 0 || ref.Size > MaxBytes {
		return "", errors.New("invalid artifact reference")
	}
	return "v1/" + ref.TenantID + "/" + ref.Kind + "/" + ref.SHA256, nil
}
