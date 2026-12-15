// SPDX-License-Identifier: Apache-2.0

package locales

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"go.yaml.in/yaml/v3"

	"anetos.dev/anetos/i18n"
)

// The English text of anetos make:auth and of the single-page apps
// (anetos new --frontend, and make:auth's pages in them), in the cli
// module.
const (
	authTemplate    = "internal/scaffold/templates/auth/locale.yaml.tmpl"
	apiAuthTemplate = "internal/scaffold/templates/auth/api/locale.yaml.tmpl"
	spaTemplate     = "internal/scaffold/templates/spa-common/locales/spa.yaml.tmpl"
	spaAuthTemplate = "internal/scaffold/templates/auth/spa-common/locales/spa-auth.yaml.tmpl"
	// make:orgs' text (the web stack's, which the Inertia stacks and the
	// SPAs get too; an API project's alone is a subset), and make:crud
	// --org's people cards.
	orgsTemplate         = "internal/scaffold/templates/orgs/locale.yaml.tmpl"
	apiOrgsTemplate      = "internal/scaffold/templates/orgs/api/locale.yaml.tmpl"
	orgResourcesTemplate = "internal/scaffold/templates/crud/org/resources.yaml.tmpl"
)

// TestLocales checks every locale folder against the framework's English
// messages, make:auth's and the single-page apps': every key translated,
// the same placeholders, the plural forms the language needs, twelve
// months and seven days. It checks the files as each kind of app gets
// them from locale:add, which copies auth.yaml and orgs.yaml with the
// keys of the app's own English file: a web app's framework.yaml,
// auth.yaml, orgs.yaml and org_resources.yaml; an API app's with an SPA,
// framework.yaml, auth.yaml with the API's keys, spa.yaml and
// spa-auth.yaml (whose keys shared with auth.yaml must read the same:
// the web app has them from auth.yaml), orgs.yaml and
// org_resources.yaml; and an API app's, framework.yaml, auth.yaml and
// orgs.yaml with the API's keys.
func TestLocales(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "anetos.dev/anetos/cli").Output()
	if err != nil {
		t.Fatalf("finding the cli module: %v", err)
	}
	read := func(tmpl string) []byte {
		data, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(out)), tmpl))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	web := map[string][]byte{"auth.yaml": read(authTemplate), "orgs.yaml": read(orgsTemplate), "org_resources.yaml": read(orgResourcesTemplate)}
	spa := map[string][]byte{"auth.yaml": read(apiAuthTemplate), "spa.yaml": read(spaTemplate), "spa-auth.yaml": read(spaAuthTemplate),
		"orgs.yaml": read(orgsTemplate), "org_resources.yaml": read(orgResourcesTemplate)}
	api := map[string][]byte{"auth.yaml": read(apiAuthTemplate), "orgs.yaml": read(apiOrgsTemplate)}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		locale := e.Name()
		found++
		t.Run(locale, func(t *testing.T) {
			for _, app := range []struct {
				name    string
				english map[string][]byte
			}{{"a web app", web}, {"an API app with an SPA", spa}, {"an API app", api}} {
				fsys := fstest.MapFS{}
				names := []string{"framework.yaml"}
				for name, english := range app.english {
					names = append(names, name)
					fsys["en/"+name] = &fstest.MapFile{Data: english}
				}
				for _, name := range names {
					data, err := os.ReadFile(filepath.Join(locale, name))
					if err != nil {
						t.Fatal(err)
					}
					if english := app.english[name]; english != nil {
						data = only(t, data, keys(t, english)) // as locale:add copies it
					}
					fsys[locale+"/"+name] = &fstest.MapFile{Data: data}
				}
				tr, err := i18n.NewTranslator(i18n.Config{Locale: "en", Fallback: "en", Strategy: "none", Locales: []string{"en", locale}}, i18n.WithLocales(fsys))
				if err != nil {
					t.Fatalf("%s: %v", app.name, err)
				}
				var report bytes.Buffer
				n := tr.Check(&report, nil)
				if n > 0 || strings.Contains(report.String(), "note:") {
					t.Errorf("locale:check, as %s:\n%s", app.name, report.String())
				}
			}
			// The keys spa-auth.yaml shares with auth.yaml read the same.
			auth, spaAuth := messages(t, filepath.Join(locale, "auth.yaml")), messages(t, filepath.Join(locale, "spa-auth.yaml"))
			for key, text := range spaAuth {
				if a, ok := auth[key]; ok && a != text {
					t.Errorf("%s: spa-auth.yaml has %q, auth.yaml %q", key, text, a)
				}
			}
		})
	}
	if found == 0 {
		t.Fatal("no locale folders")
	}
}

// keys returns a catalog's message keys.
func keys(t *testing.T, data []byte) map[string]bool {
	t.Helper()
	k := map[string]bool{}
	for key := range parse(t, data) {
		k[key] = true
	}
	return k
}

// only returns a catalog with the messages of keep alone.
func only(t *testing.T, data []byte, keep map[string]bool) []byte {
	t.Helper()
	var tree map[string]any
	if err := yaml.Unmarshal(data, &tree); err != nil {
		t.Fatal(err)
	}
	var prune func(prefix string, m map[string]any)
	prune = func(prefix string, m map[string]any) {
		for k, v := range m {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			sub, ok := v.(map[string]any)
			switch {
			case ok && sub["other"] == nil:
				prune(key, sub)
				if len(sub) == 0 {
					delete(m, k)
				}
			case !keep[key]:
				delete(m, k)
			}
		}
	}
	prune("", tree)
	out, err := yaml.Marshal(tree)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// messages reads a catalog file's messages by key: text, or a plural
// message's forms.
func messages(t *testing.T, file string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return parse(t, data)
}

// parse reads a catalog's messages by key: text, or a plural message's
// forms.
func parse(t *testing.T, data []byte) map[string]string {
	t.Helper()
	var tree map[string]any
	if err := yaml.Unmarshal(data, &tree); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	var walk func(prefix string, node any)
	walk = func(prefix string, node any) {
		m, ok := node.(map[string]any)
		if !ok || m["other"] != nil {
			out[prefix] = fmt.Sprint(node)
			return
		}
		for k, v := range m {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			walk(key, v)
		}
	}
	walk("", tree)
	return out
}
