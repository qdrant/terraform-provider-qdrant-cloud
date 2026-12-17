package qdrant

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// retiredPermissions holds permission values Qdrant Cloud no longer stores on a role.
//
// `refresh:access_token` was never usable by a customer: it guards `GetToken`, which refuses any
// actor that is not a service account, and a service reads the permission from its own token
// claims rather than from a role. It reached customer roles through a rename migration and was
// then offered by the console role editor, so configurations written before it was retired may
// still name it. The platform now rejects a role write that carries it.
//
// The provider drops these values from the request and copies them back into state, so such a
// configuration keeps applying cleanly instead of failing on a name the platform refuses.
var retiredPermissions = map[string]struct{}{
	"refresh:access_token": {},
}

// isRetiredPermission reports whether a permission value is one the platform no longer accepts.
func isRetiredPermission(value string) bool {
	_, retired := retiredPermissions[value]
	return retired
}

// retiredPermissionsOf returns the retired permission values the resource currently carries, in a
// stable order. It reads whatever `permissions` holds at the time of the call: the configuration
// during a create or an update, and the prior state during a read.
func retiredPermissionsOf(d *schema.ResourceData) []string {
	seen := make(map[string]struct{})
	for _, item := range getInterfaceSliceFromSchemaValue(d.Get(rolePermissionsFieldName)) {
		if item == nil {
			continue
		}
		value, ok := item.(map[string]interface{})["value"].(string)
		if ok && isRetiredPermission(value) {
			seen[value] = struct{}{}
		}
	}

	out := make([]string, 0, len(seen))
	for value := range seen {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

// keepRetiredPermissions appends retired values back onto the permissions read from the platform.
//
// The platform never returns them, so without this the set in state would differ from the set in
// the configuration and every plan would show the same diff for a change the provider refuses to
// send. `permissionHashFunc` keys the set on `value` alone, so the empty category is not part of
// the set identity.
func keepRetiredPermissions(permissions []interface{}, retired []string) []interface{} {
	for _, value := range retired {
		permissions = append(permissions, map[string]interface{}{
			"value":    value,
			"category": "",
		})
	}
	return permissions
}

// applyRetiredPermissions puts the retired values back into the fields about to be written to
// state. It is a no-op when the resource names none of them.
func applyRetiredPermissions(fields map[string]interface{}, retired []string) map[string]interface{} {
	if len(retired) == 0 {
		return fields
	}
	permissions, _ := fields[rolePermissionsFieldName].([]interface{})
	fields[rolePermissionsFieldName] = keepRetiredPermissions(permissions, retired)
	return fields
}

// retiredPermissionsWarning reports the values the provider left out of the request, so the
// difference between the configuration and what the platform stores is visible rather than silent.
func retiredPermissionsWarning(roleName string, retired []string) diag.Diagnostic {
	return diag.Diagnostic{
		Severity: diag.Warning,
		Summary:  "Retired permissions were not sent to Qdrant Cloud",
		Detail: fmt.Sprintf(
			"Role %q lists %s, which Qdrant Cloud no longer grants. The provider left %s out of the request and kept %s in state so this configuration keeps applying. Remove %s from the configuration.",
			roleName,
			quotedList(retired),
			pluralise(retired, "it", "them"),
			pluralise(retired, "it", "them"),
			pluralise(retired, "it", "them"),
		),
		AttributePath: nil,
	}
}

// quotedList renders values as a readable, quoted list.
func quotedList(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, fmt.Sprintf("%q", value))
	}
	return strings.Join(quoted, ", ")
}

// pluralise picks a word based on how many values there are.
func pluralise(values []string, singular, plural string) string {
	if len(values) == 1 {
		return singular
	}
	return plural
}
