package standards

import (
	"strings"
	"testing"
	"testing/fstest"
)

const demoManifest = `name: demo
description: A demo layer
instructions: agents.md
files:
  - from: files/lint.yml
    to: .lint.yml
verify: [lint]
locked: [lint]
coverage_min: 80
tools:
  go: 1.2.3
`

// demoLayer returns a valid layer, with the given files replaced. An empty value removes the file.
func demoLayer(changes map[string]string) fstest.MapFS {
	files := map[string]string{
		"demo/manifest.yaml":         demoManifest,
		"demo/agents.md":             "Rules.\n",
		"demo/files/lint.yml":        "a: b\n",
		"demo/skills/tidy/SKILL.md":  "---\nname: tidy\ndescription: Tidy up.\n---\n\nSteps.\n",
		"demo/skills/tidy/extras.md": "More.\n",
	}
	for name, content := range changes {
		files[name] = content
	}
	fsys := fstest.MapFS{}
	for name, content := range files {
		if content != "" {
			fsys[name] = &fstest.MapFile{Data: []byte(content)}
		}
	}
	return fsys
}

func TestLoadReadsLayer(t *testing.T) {
	layer, err := Load(demoLayer(nil), "demo")
	if err != nil {
		t.Fatal(err)
	}
	if layer.Name != "demo" || layer.CoverageMin != 80 || layer.Tools["go"] != "1.2.3" {
		t.Errorf("manifest values not loaded: %+v", layer)
	}
	if len(layer.Files) != 1 || layer.Files[0] != (File{From: "files/lint.yml", To: ".lint.yml"}) {
		t.Errorf("files = %+v", layer.Files)
	}
	if len(layer.Skills) != 1 || layer.Skills[0] != (Skill{Name: "tidy", Description: "Tidy up."}) {
		t.Errorf("skills = %+v", layer.Skills)
	}
}

func TestLoadRejectsBrokenLayer(t *testing.T) {
	const skill = "demo/skills/tidy/SKILL.md"
	manifest := func(old, replacement string) map[string]string {
		return map[string]string{"demo/manifest.yaml": strings.Replace(demoManifest, old, replacement, 1)}
	}
	tests := []struct {
		name    string
		changes map[string]string
		wantErr string
	}{
		{"missing manifest", map[string]string{"demo/manifest.yaml": ""}, "manifest.yaml"},
		{"unknown manifest key", manifest("verify:", "verfy:"), "verfy"},
		{"name differs from folder", manifest("name: demo", "name: other"), `name "other"`},
		{"no description", manifest("description: A demo layer", "description: ''"), "description"},
		{"missing instructions", map[string]string{"demo/agents.md": ""}, "agents.md"},
		{"missing file", map[string]string{"demo/files/lint.yml": ""}, "files/lint.yml"},
		{"target outside the project", manifest("to: .lint.yml", "to: ../lint.yml"), "../lint.yml"},
		{"locked gate that is not verified", manifest("locked: [lint]", "locked: [secrets]"), "secrets"},
		{"fast task that is not verified", manifest("locked: [lint]", "locked: [lint]\nverify_fast: [unit]"), "unit"},
		{"file nothing refers to", map[string]string{"demo/files/stray.yml": "a: b\n"}, "files/stray.yml"},
		{"folder without a SKILL.md", map[string]string{skill: ""}, "skills/tidy"},
		{"skill without frontmatter", map[string]string{skill: "Steps.\n"}, "frontmatter"},
		{"skill name differs from folder", map[string]string{skill: "---\nname: other\ndescription: x\n---\n"}, `name "other"`},
		{"skill without description", map[string]string{skill: "---\nname: tidy\n---\n"}, "description"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(demoLayer(tt.changes), "demo")
			if err == nil {
				t.Fatal("Load succeeded, want an error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %q does not mention %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadRejectsInvalidSkillName(t *testing.T) {
	fsys := demoLayer(map[string]string{"demo/skills/Bad_Name/SKILL.md": "---\nname: Bad_Name\ndescription: x\n---\n"})
	if _, err := Load(fsys, "demo"); err == nil || !strings.Contains(err.Error(), "Bad_Name") {
		t.Errorf("error = %v, want one naming Bad_Name", err)
	}
}

// layerFS returns a minimal core and stack that each have one skill.
func layerFS(coreSkill, stackSkill string) fstest.MapFS {
	fsys := fstest.MapFS{}
	add := func(dir, name, skill string) {
		fsys[dir+"/manifest.yaml"] = &fstest.MapFile{Data: []byte("name: " + name + "\ndescription: x\ninstructions: agents.md\n")}
		fsys[dir+"/agents.md"] = &fstest.MapFile{Data: []byte("Rules.\n")}
		fsys[dir+"/skills/"+skill+"/SKILL.md"] = &fstest.MapFile{Data: []byte("---\nname: " + skill + "\ndescription: x\n---\n")}
	}
	add("core", "core", coreSkill)
	add("stacks/go", "go", stackSkill)
	return fsys
}

func TestLoadAllReturnsCoreThenStacks(t *testing.T) {
	layers, err := LoadAll(layerFS("one", "two"))
	if err != nil {
		t.Fatal(err)
	}
	if len(layers) != 2 || layers[0].Name != "core" || layers[1].Name != "go" {
		t.Errorf("layers = %+v, want core then go", layers)
	}
}

func TestLoadAllRejectsDuplicateSkills(t *testing.T) {
	_, err := LoadAll(layerFS("same", "same"))
	if err == nil || !strings.Contains(err.Error(), `"same"`) {
		t.Errorf("error = %v, want one naming the duplicate skill", err)
	}
}
