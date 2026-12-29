// Package approval reads and writes the record that says the owner read the
// documents of a specification and approves it for code generation. The
// record lives beside the specification's folder, under
// records/approvals/<version>.yaml, and holds a digest of the
// specification's files, so that any later change voids it.
package approval

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/disk"
	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/verified"
)

// Record is one approval.
type Record struct {
	Version    string `yaml:"version"`
	ApprovedBy string `yaml:"approvedBy"`
	Date       string `yaml:"date"`
	// Session is the session, test session or communication record in
	// which the role read the documents, or "" when none was named
	// (ADR-239).
	Session   string   `yaml:"session"`
	Documents []string `yaml:"documents"`
	Digest    string   `yaml:"digest"`
	// Commit is the commit the specification's folder was at when it was
	// approved, or "" outside a git repository or when the folder had
	// changes not committed (ADR-224).
	Commit string `yaml:"commit"`
}

type file struct {
	SpecarchRecord string   `yaml:"specarchRecord"`
	Kind           string   `yaml:"kind"`
	Version        string   `yaml:"version"`
	ApprovedBy     string   `yaml:"approvedBy"`
	Date           string   `yaml:"date"`
	Session        string   `yaml:"session"`
	Documents      []string `yaml:"documents"`
	Digest         string   `yaml:"digest"`
	Commit         string   `yaml:"commit"`
}

// Folder is where a specification's approvals live: records/approvals/
// beside the specification's folder.
func Folder(specDir string) string {
	abs, err := filepath.Abs(specDir)
	if err != nil {
		abs = specDir
	}
	return filepath.Join(filepath.Dir(abs), "records", "approvals")
}

// Path is the record file of one version.
func Path(specDir, version string) string {
	return filepath.Join(Folder(specDir), version+".yaml")
}

// Name is the record file as it is named to the reader: its path beside the
// specification's folder, the same wherever the program runs, so that a
// generated document that names it is the same wherever it is made.
func Name(version string) string {
	return "records/approvals/" + version + ".yaml"
}

// Digest is the SHA-256 of every .yaml file under the specification's
// folder, taken in byte order of their paths relative to that folder, each
// as its path, a zero byte, its bytes and a zero byte. A file's problem
// marks are left out: they say what a run found, not what was approved, so
// writing or removing them never voids an approval. So are the ticks of its
// elements, which say who read what was approved (ADR-262).
func Digest(specDir string) (string, error) {
	var paths []string
	err := filepath.WalkDir(specDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != specDir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".yaml") {
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	rel := map[string]string{}
	var keys []string
	for _, p := range paths {
		r, err := filepath.Rel(specDir, p)
		if err != nil {
			return "", err
		}
		r = filepath.ToSlash(r)
		rel[r] = p
		keys = append(keys, r)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		data, err := os.ReadFile(rel[k])
		if err != nil {
			return "", err
		}
		h.Write([]byte(k))
		h.Write([]byte{0})
		h.Write(verified.Strip(k, source.StripMarks(data)))
		h.Write([]byte{0})
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// Read returns the approval of a version, nil when there is none, or an
// error when the file is there but is not an approval record.
func Read(specDir, version string) (*Record, error) {
	data, err := os.ReadFile(Path(specDir, version))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f file
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s is not a record file (%v)", Name(version), err)
	}
	switch {
	case f.Kind != "approval":
		return nil, fmt.Errorf("%s is a record of kind %q, not an approval", Name(version), f.Kind)
	case f.Version != version:
		return nil, fmt.Errorf("%s says version %s, but its name says %s", Name(version), f.Version, version)
	case f.Digest == "" || f.ApprovedBy == "" || f.Date == "":
		return nil, fmt.Errorf("%s is missing digest, approvedBy or date", Name(version))
	}
	return &Record{Version: f.Version, ApprovedBy: f.ApprovedBy, Date: f.Date, Session: f.Session, Documents: f.Documents, Digest: f.Digest, Commit: f.Commit}, nil
}

// Write writes the approval of r.Version through w, replacing an earlier
// one.
func Write(w *disk.Writer, specDir string, r Record) error {
	var b strings.Builder
	b.WriteString("specarchRecord: \"" + metamodel.Current + "\"\n")
	b.WriteString("kind: approval\n")
	fmt.Fprintf(&b, "version: %s\n", r.Version)
	fmt.Fprintf(&b, "approvedBy: %s\n", r.ApprovedBy)
	fmt.Fprintf(&b, "date: %q\n", r.Date)
	if r.Session != "" {
		fmt.Fprintf(&b, "session: %s\n", r.Session)
	}
	if len(r.Documents) > 0 {
		fmt.Fprintf(&b, "documents: [%s]\n", strings.Join(r.Documents, ", "))
	}
	fmt.Fprintf(&b, "digest: %s\n", r.Digest)
	if r.Commit != "" {
		fmt.Fprintf(&b, "commit: %s\n", r.Commit)
	}
	return w.WriteFile(Path(specDir, r.Version), []byte(b.String()), 0o644)
}

// Commit is the commit the specification's folder is at, so that diff
// against it later shows an approver only what changed since (ADR-224):
// HEAD of the git repository the folder is in, when every file under the
// folder is committed. Outside a repository it is "" with no note; in a
// repository whose folder has changes not committed it is "" and note
// says why, since HEAD would not hold what was approved.
func Commit(specDir string) (commit, note string) {
	if out, err := exec.Command("git", "-C", specDir, "rev-parse", "--is-inside-work-tree").Output(); err != nil || strings.TrimSpace(string(out)) != "true" {
		return "", ""
	}
	status, err := exec.Command("git", "-C", specDir, "status", "--porcelain", "--", ".").Output()
	if err != nil {
		return "", fmt.Sprintf("the approval records no commit: git status failed under %s (%v)", specDir, err)
	}
	if lines := strings.TrimSpace(string(status)); lines != "" {
		n := strings.Count(lines, "\n") + 1
		return "", fmt.Sprintf("the approval records no commit: %d file%s under %s %s changes not committed, so no commit holds what was approved; commit them and approve again, and diff can then compare against the approval", n, map[bool]string{true: "s", false: ""}[n > 1], specDir, map[bool]string{true: "have", false: "has"}[n > 1])
	}
	head, err := exec.Command("git", "-C", specDir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Sprintf("the approval records no commit: git rev-parse HEAD failed under %s (%v)", specDir, err)
	}
	return strings.TrimSpace(string(head)), ""
}

// State says, in one sentence, where a version's approval stands against
// the files as they are now: approved, not approved, or void.
func State(specDir, version string) (approved bool, text string) {
	return StateSaying(specDir, version, func(role string) string { return role })
}

// StateSaying is State with the approver as say gives it: a document for
// everyone does not give the role of an internal stakeholder (ADR-119).
func StateSaying(specDir, version string, say func(role string) string) (approved bool, text string) {
	rec, err := Read(specDir, version)
	switch {
	case err != nil:
		return false, err.Error()
	case rec == nil:
		return false, fmt.Sprintf("not approved: there is no %s beside the specification", Name(version))
	}
	digest, err := Digest(specDir)
	if err != nil {
		return false, fmt.Sprintf("not approved: the files cannot be read (%v)", err)
	}
	if digest != rec.Digest {
		return false, fmt.Sprintf("not approved: the approval of %s by %s no longer matches the files", rec.Date, say(rec.ApprovedBy))
	}
	return true, fmt.Sprintf("approved on %s by %s", rec.Date, say(rec.ApprovedBy))
}
