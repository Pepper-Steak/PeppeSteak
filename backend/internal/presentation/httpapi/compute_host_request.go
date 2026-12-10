package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func isComputeHostUpdate(r *http.Request) bool {
	id, underHosts := strings.CutPrefix(r.URL.Path, "/api/v1/admin/compute-hosts/")

	return r.Method == http.MethodPatch && underHosts && id != "" && !strings.Contains(id, "/")
}

// validateUpdateComputeHostFields は、null を許さない任意項目と、容量の3項目の必須を確かめる。
// 省略や null を 0 と読むと、貸出容量を意図せず 0 にしてしまうため。
func validateUpdateComputeHostFields(contents []byte) error {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(contents, &fields)
	if err != nil {
		return fmt.Errorf("decode compute host update fields: %w", err)
	}

	optional := []string{"capacity", "maintenance"}
	present := make([]string, 0, len(optional))

	for _, name := range optional {
		if _, exists := fields[name]; exists {
			present = append(present, name)
		}
	}

	err = requireFields(fields, "", present)
	if err != nil {
		return err
	}

	if _, hasCapacity := fields["capacity"]; hasCapacity {
		return requireObjectFields(
			fields["capacity"],
			"capacity.",
			[]string{"cpuCores", "memoryMiB", "storageGiB"},
		)
	}

	return nil
}
