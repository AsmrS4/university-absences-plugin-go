package utils

import "gopkg.in/yaml.v3"

type FieldOption struct {
	Value string            `yaml:"value"`
	Label map[string]string `yaml:"label"`
}

type FieldConfig struct {
	Name     string            `yaml:"name"`
	Label    map[string]string `yaml:"label"`
	Type     string            `yaml:"type"`
	Pattern  string            `yaml:"pattern"`
	Required bool              `yaml:"required"`
	Options  []FieldOption     `yaml:"options,omitempty"`
}

type BranchCase struct {
	Value   string       `yaml:"value,omitempty"`
	Default bool         `yaml:"default,omitempty"`
	Steps   []StepConfig `yaml:"steps"`
}

type BranchConfig struct {
	On    string       `yaml:"on"`
	Cases []BranchCase `yaml:"cases"`
}

type StepConfig struct {
	Field  string        `yaml:"field,omitempty"`
	Branch *BranchConfig `yaml:"branch,omitempty"`
}

type AbsencesTypeConfig struct {
	ID                  string            `yaml:"id"`
	DisplayName         map[string]string `yaml:"display_name"`
	Fields              []FieldConfig     `yaml:"fields"`
	Steps               []StepConfig      `yaml:"steps"`
	RequiresAttachments bool              `yaml:"requires_attachments"`
	MaxAttachments      int               `yaml:"max_attachments"`
}

type AbsencesTypesConfig struct {
	Types []AbsencesTypeConfig `yaml:"types"`
}

func ParseAbsenceTypes(data []byte) (map[string]AbsencesTypeConfig, error) {
	var cfg AbsencesTypesConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	registry := make(map[string]AbsencesTypeConfig)
	for _, t := range cfg.Types {
		registry[t.ID] = t
	}
	return registry, nil
}
