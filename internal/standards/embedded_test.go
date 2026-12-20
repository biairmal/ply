package standards

import (
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"text/template"

	"go.yaml.in/yaml/v3"

	embedded "github.com/biairmal/ply/standards"
)

func loadEmbedded(t *testing.T) []Layer {
	t.Helper()
	layers, err := LoadAll(embedded.FS)
	if err != nil {
		t.Fatal(err)
	}
	return layers
}

func TestEmbeddedLayersHaveTheAgreedContent(t *testing.T) {
	var names, skills []string
	for _, layer := range loadEmbedded(t) {
		names = append(names, layer.Name)
		for _, skill := range layer.Skills {
			skills = append(skills, skill.Name)
		}
	}
	if !slices.Equal(names, []string{"core", "go"}) {
		t.Errorf("layers = %v", names)
	}
	want := []string{
		"work", "fix-ladder", "prune-prose", "e2e-proof", "go-testing",
	}
	for _, name := range want {
		if !slices.Contains(skills, name) {
			t.Errorf("skill %s is missing", name)
		}
	}
}

func TestEmbeddedLayersDefineTheirVerifyTasks(t *testing.T) {
	for _, layer := range loadEmbedded(t) {
		target := ".ply/tasks/" + layer.Name + ".yml"
		i := slices.IndexFunc(layer.Files, func(f File) bool { return f.To == target })
		if i < 0 {
			t.Errorf("%s writes no %s", layer.Name, target)
			continue
		}
		data, err := fs.ReadFile(embedded.FS, path.Join(layer.Dir, layer.Files[i].From))
		if err != nil {
			t.Fatal(err)
		}
		var taskfile struct {
			Tasks map[string]any `yaml:"tasks"`
		}
		if err := yaml.Unmarshal(data, &taskfile); err != nil {
			t.Fatal(err)
		}
		for _, task := range layer.Verify {
			if _, ok := taskfile.Tasks[task]; !ok {
				t.Errorf("%s verifies %q, which %s does not define", layer.Name, task, target)
			}
		}
	}
}

func TestEmbeddedFilesParse(t *testing.T) {
	for _, layer := range loadEmbedded(t) {
		for _, file := range layer.Files {
			name := path.Join(layer.Dir, file.From)
			data, err := fs.ReadFile(embedded.FS, name)
			if err != nil {
				t.Fatal(err)
			}
			content := string(data)
			if strings.HasSuffix(name, ".tmpl") {
				tmpl, err := template.New(name).Option("missingkey=error").Parse(content)
				if err != nil {
					t.Error(err)
					continue
				}
				var out strings.Builder
				if err := tmpl.Execute(&out, map[string]string{"PlyVersion": "v1.2.3"}); err != nil {
					t.Error(err)
					continue
				}
				content = out.String()
			}
			if ext := path.Ext(file.To); ext == ".yml" || ext == ".yaml" {
				var parsed any
				if err := yaml.Unmarshal([]byte(content), &parsed); err != nil {
					t.Errorf("%s: %v", name, err)
				}
			}
		}
	}
}

func TestWorkSkillLinksEveryPlaybook(t *testing.T) {
	const dir = "core/skills/work"
	router, err := fs.ReadFile(embedded.FS, dir+"/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	var linked []string
	for _, match := range regexp.MustCompile(`\]\((playbooks/[^)]+)\)`).FindAllStringSubmatch(string(router), -1) {
		linked = append(linked, path.Join(dir, match[1]))
	}
	files, err := fs.Glob(embedded.FS, dir+"/playbooks/*")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(linked)
	if !slices.Equal(linked, files) {
		t.Errorf("SKILL.md links %v, but the playbooks are %v", linked, files)
	}
	if len(files) != 6 {
		t.Errorf("found %d playbooks, want 6", len(files))
	}
}
