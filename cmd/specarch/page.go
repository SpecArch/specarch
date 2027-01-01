package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch"
	"github.com/SpecArch/specarch/internal/generate"
	"github.com/SpecArch/specarch/internal/source"
)

// The html target of specarch document (ADR-276). The program makes the
// content of the page and Python draws it, with the files of page/ inside
// the program or those of --template in their place.

// pageOptions are the options only the html target takes.
type pageOptions struct {
	open               bool
	template, by, name string
	port               int
	given              []string // the options given, as written
}

// pageArgs takes the options of the html target out of the arguments.
func pageArgs(args []string) (o pageOptions, rest []string, msg string) {
	values := map[string]*string{"--template": &o.template, "--by": &o.by, "--name": &o.name, "--port": new(string)}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		option, value, joined := strings.Cut(a, "=")
		into, takes := values[option]
		if a != "--open" && !takes {
			rest = append(rest, a)
			continue
		}
		if slices.Contains(o.given, option) {
			return o, nil, fmt.Sprintf("%s is given twice; give it once", option)
		}
		o.given = append(o.given, option)
		if a == "--open" {
			o.open = true
			continue
		}
		if !joined {
			if i+1 < len(args) {
				i++
				value = args[i]
			}
		}
		if value == "" {
			return o, nil, option + " needs a value: " + map[string]string{"--template": "a folder", "--by": "the key of a stakeholder", "--name": "the name of the person", "--port": "a number from 1 to 65535"}[option]
		}
		*into = value
	}
	if p := *values["--port"]; p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return o, nil, fmt.Sprintf("--port %s is no port; a port is a number from 1 to 65535", p)
		}
		o.port = n
	}
	return o, rest, ""
}

// misfit says why the options do not go with the target or the others.
func (o pageOptions) misfit(target, out string, writesNothing, everyone bool) string {
	switch {
	case len(o.given) == 0:
		return ""
	case target != "html":
		return fmt.Sprintf("specarch document %s has no %s: it is for the html target", target, strings.Join(o.given, ", "))
	case !o.open && (o.port != 0 || o.by != "" || o.name != ""):
		return "--port, --by and --name go with --open, which serves the page; the page as a file saves nothing"
	case o.open && (out != "" || writesNothing || everyone):
		return "--open serves the page and writes none, so it goes with no --out, --check, --dry-run or --audience"
	}
	return ""
}

// page makes the text of the page.
func (l loaded) page(root *yaml.Node, relRoot string, impls []generate.Implementation, st *generate.State, template string, stderr io.Writer) (string, error) {
	files, remove, err := pageFiles(template)
	if err != nil {
		return "", err
	}
	defer remove()
	parts, err := projectParts(filepath.Join(l.spec.Dir, "page"))
	if err != nil {
		return "", err
	}
	if st.Withheld != nil && len(parts) > 0 {
		fmt.Fprintf(stderr, "specarch document html: %s of %s left out of a page for everyone: SpecArch cannot tell what in them is internal\n", plural(len(parts), "file"), filepath.Join(l.spec.Dir, "page"))
		parts = nil
	}
	content, err := json.Marshal(generate.PageContent(root, relRoot, impls, st, generate.PageInput{Place: l.placeOf(), Parts: parts}))
	if err != nil {
		return "", fmt.Errorf("its content cannot be written as JSON: %v", err)
	}
	python, err := findPython()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	render := filepath.Join(files, "render.py")
	cmd := exec.CommandContext(ctx, python, "-I", "-B", render)
	var out, said bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(content), &out, &said
	err = cmd.Run()
	if err == nil && out.Len() == 0 {
		err = errors.New("it wrote no page")
	}
	if err != nil {
		return "", fmt.Errorf("%s with render.py: %v: %s", python, err, strings.TrimSpace(said.String()))
	}
	_, _ = stderr.Write(said.Bytes())
	return out.String(), nil
}

// placeOf finds a value of the specification as written: its pointer, and
// its file from the specification's folder with the line.
func (l loaded) placeOf() func(n *yaml.Node) (string, string) {
	type place struct{ pointer, at string }
	places := map[*yaml.Node]place{}
	var walk func(n *yaml.Node, tokens []string, file string, line int)
	walk = func(n *yaml.Node, tokens []string, file string, line int) {
		n = source.Deref(n)
		if n == nil || l.spec.Derived[n] {
			return
		}
		if f := l.spec.Files[n]; f != "" {
			file = f
		}
		if _, ok := places[n]; ok {
			return
		}
		if rel, err := filepath.Rel(l.spec.Dir, file); err == nil && file != "" && line > 0 {
			places[n] = place{source.Pointer(tokens...), fmt.Sprintf("%s:%d", filepath.ToSlash(rel), line)}
		}
		switch n.Kind {
		case yaml.MappingNode:
			for _, p := range source.Pairs(n) {
				in := file
				if f := l.spec.Files[p.Key]; f != "" {
					in = f
				}
				walk(p.Value, append(slices.Clone(tokens), p.Key.Value), in, p.Key.Line)
			}
		case yaml.SequenceNode:
			for i, item := range n.Content {
				walk(item, append(slices.Clone(tokens), strconv.Itoa(i)), file, item.Line)
			}
		}
	}
	walk(l.spec.Root, nil, l.spec.RootFile, 0)
	for _, i := range l.impls {
		walk(i.Node, nil, i.Path, 0)
	}
	return func(n *yaml.Node) (string, string) {
		p := places[source.Deref(n)]
		return p.pointer, p.at
	}
}

// projectParts are the files the project adds to the page: the Markdown
// and SVG files of page/ beside the root file, and of each folder in it,
// which is a tab.
func projectParts(dir string) ([]generate.ProjectPart, error) {
	var out []generate.ProjectPart
	read := func(folder, tab string) ([]string, error) {
		entries, err := os.ReadDir(folder)
		if err != nil {
			return nil, err
		}
		var folders []string
		for _, e := range entries {
			name := e.Name()
			switch {
			case strings.HasPrefix(name, "."):
			case e.IsDir():
				folders = append(folders, name)
			case strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".svg"):
				text, err := os.ReadFile(filepath.Join(folder, name))
				if err != nil {
					return nil, err
				}
				out = append(out, generate.ProjectPart{Tab: tab, Name: name, Text: string(text)})
			}
		}
		return folders, nil
	}
	folders, err := read(dir, "")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	for _, f := range folders {
		if err == nil {
			_, err = read(filepath.Join(dir, f), f)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read the parts the project adds: %v", err)
	}
	return out, nil
}

// pageFiles puts the files the page is drawn with into a folder of its own:
// those of the program, and those of --template in their place.
func pageFiles(template string) (dir string, remove func(), err error) {
	entries, err := fs.ReadDir(specarch.Page, "page")
	if err != nil {
		return "", nil, err
	}
	if template != "" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		found, err := os.ReadDir(template)
		if err != nil {
			return "", nil, fmt.Errorf("--template: %v", err)
		}
		if !slices.ContainsFunc(found, func(e fs.DirEntry) bool { return slices.Contains(names, e.Name()) }) {
			return "", nil, fmt.Errorf("--template %s has none of the files %s", template, strings.Join(names, ", "))
		}
	}
	dir, err = os.MkdirTemp("", "specarch-page-")
	if err != nil {
		return "", nil, err
	}
	remove = func() { _ = os.RemoveAll(dir) }
	for _, e := range entries {
		data, err := fs.ReadFile(specarch.Page, "page/"+e.Name())
		if err == nil && template != "" {
			own, readErr := os.ReadFile(filepath.Join(template, e.Name()))
			if readErr == nil {
				data = own
			} else if !errors.Is(readErr, fs.ErrNotExist) {
				err = readErr
			}
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, e.Name()), data, 0o600)
		}
		if err != nil {
			remove()
			return "", nil, err
		}
	}
	return dir, remove, nil
}

// findPython is the Python that draws the page.
func findPython() (string, error) {
	path, err := exec.LookPath("python3")
	if err == nil {
		return path, nil
	}
	if runtime.GOOS == "windows" {
		if path, err := exec.LookPath("python"); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("specarch document html draws the page with Python 3.9 or later, and there is no python3 (%v); install Python 3 from python.org or with the system's package manager, and run it again; every other target and command works without it", err)
}

// findChrome is the Chrome that opens a page before it is written: the one
// CHROME names, else one that is installed; "" for none, and off when
// CHROME says off.
func findChrome() (path string, off bool) {
	switch c := os.Getenv("CHROME"); c {
	case "":
	case "off":
		return "", true
	default:
		return c, false
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, false
		}
	}
	home, _ := os.UserHomeDir()
	for _, p := range []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", filepath.Join(home, "Applications/Google Chrome.app/Contents/MacOS/Google Chrome"), "/Applications/Chromium.app/Contents/MacOS/Chromium"} {
		if _, err := os.Stat(p); err == nil {
			return p, false
		}
	}
	return "", false
}

var drawnAttribute = regexp.MustCompile(`<html[^>]* data-drawn="([^"]*)"`)

// checkDrawn opens each page that changed in Chrome, without a window. The
// page says in data-drawn whether its script came to its end. A page that
// does not draw is not written, so the last good one stays.
func checkDrawn(plan []planned, stderr io.Writer) int {
	chrome, off := findChrome()
	if off {
		return 0
	}
	for _, p := range plan {
		if old, err := os.ReadFile(p.path); err == nil && string(old) == p.content {
			continue
		}
		if chrome == "" {
			fmt.Fprintf(stderr, "specarch document html: Chrome is not installed, so nobody checked that %s draws; open it in a browser and look\n", p.path)
			continue
		}
		fault, unchecked := drawn(chrome, p.content)
		if unchecked != "" {
			fmt.Fprintf(stderr, "specarch document html: %s could not open the page (%s), so nobody checked that %s draws; open it in a browser and look\n", chrome, unchecked, p.path)
			continue
		}
		if fault != "" {
			fmt.Fprintf(stderr, "specarch document html: %s is not written, and the last good page stays: %s\n", p.path, fault)
			return 2
		}
	}
	return 0
}

// drawn opens a page and gives what the page did not draw, or why Chrome
// could not say.
func drawn(chrome, page string) (fault, unchecked string) {
	dir, err := os.MkdirTemp("", "specarch-chrome-")
	if err != nil {
		return "", err.Error()
	}
	defer func() { _ = os.RemoveAll(dir) }()
	file := filepath.Join(dir, "page.html")
	if err := os.WriteFile(file, []byte(page), 0o600); err != nil {
		return "", err.Error()
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	address := url.URL{Scheme: "file", Path: filepath.ToSlash(file)}
	cmd := exec.CommandContext(ctx, chrome, "--headless=new", "--disable-gpu", "--no-first-run", "--user-data-dir="+filepath.Join(dir, "profile"), "--virtual-time-budget=5000", "--dump-dom", address.String())
	var out, said bytes.Buffer
	cmd.Stdout, cmd.Stderr, cmd.WaitDelay = &out, &said, 5*time.Second
	err = cmd.Run()
	if m := drawnAttribute.FindSubmatch(out.Bytes()); m != nil {
		if string(m[1]) == "yes" {
			return "", ""
		}
		return "the page says: " + string(m[1]), ""
	}
	if err != nil || out.Len() == 0 {
		lines := strings.Split(strings.TrimSpace(said.String()), "\n")
		return "", fmt.Sprintf("%v: %s", err, lines[len(lines)-1])
	}
	return "its script stopped before the page was drawn (no data-drawn on the html element); open it in Chrome and read the console", ""
}

// serveHTML runs page/serve.py for one specification until it is stopped.
func serveHTML(specs []loaded, o pageOptions, language string, stdout, stderr io.Writer) int {
	fail := func(format string, args ...any) int {
		fmt.Fprintf(stderr, "specarch document html --open: "+format+"\n", args...)
		return 2
	}
	if len(specs) != 1 {
		return fail("it serves one specification, and the folders given hold %d; name the folder of one", len(specs))
	}
	if o.by != "" {
		// A tick of a role that is no stakeholder is a warning of validate
		// at an element, and nothing names it at a line of the page.
		var keys []string
		for _, s := range source.Pairs(source.Child(specs[0].spec.Root, "stakeholders")) {
			keys = append(keys, s.Key.Value)
		}
		switch {
		case len(keys) == 0:
			return fail("--by %s is no stakeholder of %s, which names no stakeholder; add the role under stakeholders, and start it again", o.by, specs[0].spec.Dir)
		case !slices.Contains(keys, o.by):
			return fail("--by %s is no stakeholder of %s; the keys are %s", o.by, specs[0].spec.Dir, strings.Join(keys, ", "))
		}
	}
	python, err := findPython()
	if err != nil {
		return fail("%v", err)
	}
	program, err := os.Executable()
	if err != nil {
		return fail("the path of this program is not known: %v", err)
	}
	folder, err := filepath.Abs(specs[0].spec.Dir)
	if err != nil {
		return fail("%v", err)
	}
	if o.by != "" && o.name == "" {
		cmd := exec.Command("git", "-C", folder, "config", "user.name")
		name, err := cmd.Output()
		if o.name = strings.TrimSpace(string(name)); o.name == "" {
			return fail("--by needs the name of the person: git has no user.name in %s (%v); give --name", folder, err)
		}
	}
	files, remove, err := pageFiles(o.template)
	if err != nil {
		return fail("%v", err)
	}
	defer remove()
	var more []string
	if o.template != "" {
		template, err := filepath.Abs(o.template)
		if err != nil {
			return fail("%v", err)
		}
		more = append(more, "--template", template)
	}
	if language != generate.DefaultLanguage {
		more = append(more, "--language", language)
	}
	// The options of serve.py stand in the call, since they are no options
	// of this program.
	cmd := exec.Command(python, append([]string{"-I", "-B", filepath.Join(files, "serve.py"), "--specarch", program, "--folder", folder, "--port", strconv.Itoa(o.port), "--by", o.by, "--name", o.name}, more...)...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)
	if err := cmd.Start(); err != nil {
		return fail("%s does not start: %v", python, err)
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	for {
		select {
		case s := <-stop:
			if err := cmd.Process.Signal(s); err != nil {
				_ = cmd.Process.Kill() // Windows sends no signal
			}
		case err := <-ended:
			if err != nil {
				return fail("%s serve.py: %v", python, err)
			}
			return 0
		}
	}
}
