package qdrant

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roleData builds resource data holding the given permission values.
func roleData(t *testing.T, name string, values ...string) *schema.ResourceData {
	t.Helper()

	permissions := make([]interface{}, 0, len(values))
	for _, value := range values {
		permissions = append(permissions, map[string]interface{}{"value": value, "category": ""})
	}

	return schema.TestResourceDataRaw(t, accountsRoleSchema(), map[string]interface{}{
		roleNameFieldName:        name,
		rolePermissionsFieldName: permissions,
	})
}

func TestIsRetiredPermission(t *testing.T) {
	assert.True(t, isRetiredPermission("refresh:access_token"))
	assert.False(t, isRetiredPermission("read:backups"))
	assert.False(t, isRetiredPermission(""))
}

func TestExpandPermissions_DropsRetiredValues(t *testing.T) {
	permissions := expandPermissions([]interface{}{
		map[string]interface{}{"value": "read:backups"},
		map[string]interface{}{"value": "refresh:access_token"},
		map[string]interface{}{"value": "write:backups"},
	})

	require.Len(t, permissions, 2, "the retired value must not reach the request")
	assert.Equal(t, "read:backups", permissions[0].GetValue())
	assert.Equal(t, "write:backups", permissions[1].GetValue())
}

func TestExpandPermissions_KeepsEveryLiveValue(t *testing.T) {
	permissions := expandPermissions([]interface{}{
		map[string]interface{}{"value": "read:backups"},
		map[string]interface{}{"value": "write:backups"},
	})

	require.Len(t, permissions, 2)
	assert.Equal(t, "read:backups", permissions[0].GetValue())
	assert.Equal(t, "write:backups", permissions[1].GetValue())
}

func TestExpandRole_DropsRetiredAndKeepsTheRest(t *testing.T) {
	const acct = "00000000-1111-0000-0000-000000000001"

	d := roleData(t, "backup-operator", "read:backups", "refresh:access_token")

	role, err := expandRole(d, acct, false)
	require.NoError(t, err, "a role with one live permission must still apply")

	permissions := role.GetPermissions()
	require.Len(t, permissions, 1)
	assert.Equal(t, "read:backups", permissions[0].GetValue())
	assert.Equal(t, "backup-operator", role.GetName())
}

func TestExpandRole_RefusesARoleWithOnlyRetiredPermissions(t *testing.T) {
	const acct = "00000000-1111-0000-0000-000000000001"

	d := roleData(t, "token-refresher", "refresh:access_token")

	role, err := expandRole(d, acct, false)
	require.Error(t, err, "the schema needs at least one permission, so this cannot be sent")
	assert.Nil(t, role)
	assert.Contains(t, err.Error(), "token-refresher")
	assert.Contains(t, err.Error(), "refresh:access_token")
}

func TestRetiredPermissionsOf(t *testing.T) {
	d := roleData(t, "backup-operator", "read:backups", "refresh:access_token")
	assert.Equal(t, []string{"refresh:access_token"}, retiredPermissionsOf(d))

	clean := roleData(t, "backup-operator", "read:backups")
	assert.Empty(t, retiredPermissionsOf(clean))
}

func TestKeepRetiredPermissions_RestoresTheConfiguredEntry(t *testing.T) {
	fromPlatform := []interface{}{
		map[string]interface{}{"value": "read:backups", "category": "Cluster"},
	}

	got := keepRetiredPermissions(fromPlatform, []string{"refresh:access_token"})

	require.Len(t, got, 2, "state must match the configuration, or every plan shows a diff")
	assert.Equal(t, "read:backups", got[0].(map[string]interface{})["value"])
	assert.Equal(t, "refresh:access_token", got[1].(map[string]interface{})["value"])
}

func TestApplyRetiredPermissions_NoOpWithoutRetiredValues(t *testing.T) {
	fields := map[string]interface{}{
		rolePermissionsFieldName: []interface{}{
			map[string]interface{}{"value": "read:backups", "category": "Cluster"},
		},
	}

	got := applyRetiredPermissions(fields, nil)

	assert.Len(t, got[rolePermissionsFieldName], 1)
}

func TestApplyRetiredPermissions_AddsTheRetiredValueBack(t *testing.T) {
	fields := map[string]interface{}{
		rolePermissionsFieldName: []interface{}{
			map[string]interface{}{"value": "read:backups", "category": "Cluster"},
		},
	}

	got := applyRetiredPermissions(fields, []string{"refresh:access_token"})

	assert.Len(t, got[rolePermissionsFieldName], 2)
}

// The set is keyed on `value` alone, so a restored entry with an empty category still collapses
// onto the configured one instead of showing up as a second member.
func TestKeepRetiredPermissions_RestoredEntryHashesLikeTheConfiguredOne(t *testing.T) {
	configured := map[string]interface{}{"value": "refresh:access_token", "category": "Cluster"}
	restored := keepRetiredPermissions(nil, []string{"refresh:access_token"})[0]

	assert.Equal(t, permissionHashFunc(configured), permissionHashFunc(restored))
}

func TestRetiredPermissionsWarning(t *testing.T) {
	warning := retiredPermissionsWarning("backup-operator", []string{"refresh:access_token"})

	assert.Equal(t, diag.Warning, warning.Severity, "a retired name must not fail the apply")
	assert.Contains(t, warning.Detail, "backup-operator")
	assert.Contains(t, warning.Detail, "refresh:access_token")
}
