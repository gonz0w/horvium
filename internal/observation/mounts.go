// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxMountRecords = 4096

// MountRecord keeps only ZFS dataset names or nullfs source paths.
// Other filesystem types need only their mount point for overlap detection.
type MountRecord struct {
	Type, Source, Path string
	FSID               [2]int32
	ReadOnly           bool
}

type MountTable struct {
	Records                      []MountRecord
	StateDirectory, HelperSocket string
}
type mountSource func(context.Context) (MountTable, error)

type MountSummary struct {
	State    string
	Path     string `json:",omitempty"`
	ReadOnly *bool  `json:",omitempty"`
	Nested   *int   `json:",omitempty"`
}

// IsReadOnly lets templates render the observed value after checking State.
func (s MountSummary) IsReadOnly() bool { return s.ReadOnly != nil && *s.ReadOnly }

// NewWithSharing brackets the inventory collection with read-only mount samples.
// No file operation or host lookup is performed in response to preview requests.
func NewWithSharing(c Config, s Source, observer func(Result), identities identitySource, mounts mountSource) (*Manager, error) {
	m, err := NewWithIdentities(c, s, observer, identities)
	if err != nil {
		return nil, err
	}
	m.mounts = mounts
	return m, nil
}

func validMountPath(v string) bool {
	return path.IsAbs(v) && path.Clean(v) == v && utf8.ValidString(v) && strings.IndexFunc(v, unicode.IsControl) < 0
}

func (m *Manager) readMounts(ctx context.Context) MountTable {
	if m.mounts == nil || ctx.Err() != nil {
		return MountTable{}
	}
	table, err := m.mounts(ctx)
	if err != nil || !table.valid() {
		return MountTable{}
	}
	table.Records = slices.Clone(table.Records)
	return table
}

func (t MountTable) matches(other MountTable) bool {
	return t.StateDirectory == other.StateDirectory && t.HelperSocket == other.HelperSocket && slices.Equal(t.Records, other.Records)
}

// Compare complete path components so /data never matches /database.
func below(dir, v string) bool {
	if dir == "/" {
		return v != dir
	}
	suffix, ok := strings.CutPrefix(v, dir)
	return ok && strings.HasPrefix(suffix, "/")
}
func overlaps(a, b string) bool { return a == b || below(a, b) || below(b, a) }

func hasZFSControlDirectory(name string) bool {
	for component := range strings.SplitSeq(name, "/") {
		if component == ".zfs" {
			return true
		}
	}
	return false
}

func (t MountTable) inspect(dataset string, blockers []string) (MountSummary, []string) {
	if len(t.Records) == 0 {
		return MountSummary{State: "unavailable"}, append(blockers, "Mount information was unavailable or changed during collection. Refresh the inventory.")
	}
	var out MountSummary
	for _, r := range t.Records {
		if r.Type != "zfs" || r.Source != dataset {
			continue
		}
		if out.Path != "" {
			return MountSummary{State: "ambiguous"}, append(blockers, "This dataset has multiple mount points. Resolve the alternate mounts.")
		}
		readOnly := r.ReadOnly
		out = MountSummary{State: "mounted", Path: r.Path, ReadOnly: &readOnly, Nested: new(int)}
	}
	if out.Path == "" {
		return MountSummary{State: "missing"}, append(blockers, "No ZFS mount was observed for this dataset. Check its mount on the host.")
	}
	aliases, unsupportedAncestor := false, false
	matches := 0
	for _, r := range t.Records {
		if r.Path == out.Path {
			matches++
		}
		if below(out.Path, r.Path) {
			(*out.Nested)++
		}
		if r.Type != "zfs" && r.Type != "ufs" && below(r.Path, out.Path) {
			unsupportedAncestor = true
		}
		if r.Type == "nullfs" && (overlaps(out.Path, r.Source) || below(r.Path, out.Path)) {
			aliases = true
		}
	}
	if matches != 1 {
		return MountSummary{State: "ambiguous"}, append(blockers, "Multiple filesystems use this mount point. Resolve the stacked mounts.")
	}
	// First-use inspection walks the path from the root. Keep the observed
	// mount visible even when an ancestor or component prevents that walk.
	if unsupportedAncestor {
		blockers = append(blockers, "An ancestor mount is neither ZFS nor UFS. Choose a filesystem under local ZFS or UFS mounts.")
	}
	if hasZFSControlDirectory(dataset) || hasZFSControlDirectory(out.Path) {
		blockers = append(blockers, "The dataset or mount path contains a .zfs component. Choose a dedicated filesystem outside the snapshot directory.")
	}
	if *out.ReadOnly {
		blockers = append(blockers, "The filesystem is mounted read-only. Choose a writable dataset.")
	}
	if *out.Nested > 0 {
		blockers = append(blockers, "Other filesystems are mounted inside this tree. Choose a dedicated dataset without nested mounts.")
	}
	if aliases {
		blockers = append(blockers, "A nullfs mount overlaps this tree. Resolve the alternate access path.")
	}
	for _, reserved := range []string{"/etc", "/boot", "/dev", "/root", t.StateDirectory, t.HelperSocket} {
		if overlaps(out.Path, reserved) {
			blockers = append(blockers, "The mount overlaps system or management storage. Choose a dedicated data filesystem.")
			break
		}
	}
	return out, blockers
}

func (table MountTable) valid() bool {
	if len(table.Records) == 0 || len(table.Records) > MaxMountRecords ||
		!validMountPath(table.StateDirectory) || !validMountPath(table.HelperSocket) {
		return false
	}
	for _, r := range table.Records {
		if r.Type == "" || !validMountPath(r.Path) || len(r.Path) > 1023 || len(r.Source) > 1023 ||
			(r.Type == "zfs" && r.Source == "") || (r.Type == "nullfs" && !validMountPath(r.Source)) {
			return false
		}
	}
	return true
}

// ShareRoot requires the same unambiguous, unblocked ZFS mount as the preview.
// Avoid walking through automounters or remote filesystem ancestors.
func (t MountTable) ShareRoot(dataset, mount string) (MountRecord, bool) {
	if !t.valid() || !strings.Contains(dataset, "/") || strings.HasPrefix(dataset, "/") ||
		path.Clean(dataset) != dataset || strings.ContainsAny(dataset, "@#") ||
		!utf8.ValidString(dataset) || strings.IndexFunc(dataset, unicode.IsControl) >= 0 {
		return MountRecord{}, false
	}
	for _, v := range strings.Split(dataset, "/") {
		if v == ".." || v == "." {
			return MountRecord{}, false
		}
	}
	summary, blockers := t.inspect(dataset, nil)
	if len(blockers) != 0 || summary.Path != mount || summary.State != "mounted" {
		return MountRecord{}, false
	}
	var target MountRecord
	for _, r := range t.Records {
		if r.Path == mount {
			target = r
		}
	}
	return target, target.Type == "zfs" && target.Source == dataset
}
