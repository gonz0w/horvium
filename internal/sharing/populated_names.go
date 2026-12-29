// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "strings"

// index has already established a bounded tree rooted at the selected
// directory. Check only siblings along the path used by this observation.
// Index the path once so even a deep inventory takes linear work.
func (objects preservationIndex) uniquePath(file preservedObject) bool {
	if file.kind != fileSample || objects[file.id] != file {
		return false
	}
	path := make(map[uint64]preservedObject)
	for row := file; row.parent != 0; row = objects[row.parent] {
		if !denialFileName(row.name) {
			return false
		}
		path[row.parent] = row
	}
	for _, row := range objects {
		if want, ok := path[row.parent]; ok && want.id != row.id && strings.EqualFold(want.name, row.name) {
			return false
		}
	}
	return true
}

// The inner directories and nested files use fresh parents. Only the
// outer folders and the ordinary exchange touch existing directories.
func (objects preservationIndex) availableExchangeNames(root, control, restricted uint64) bool {
	file := objects[control]
	if !objects.uniquePath(file) || !objects.uniquePath(objects[restricted]) {
		return false
	}
	for _, row := range objects {
		for i := range 2 {
			if row.parent == root && strings.EqualFold(row.name, exchangeFolder(i)) {
				return false
			}
			if row.parent == file.parent {
				_, name, renamed := exchangeNames(i)
				if strings.EqualFold(row.name, name) || strings.EqualFold(row.name, renamed) {
					return false
				}
			}
		}
	}
	return true
}
