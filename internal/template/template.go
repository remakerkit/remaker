package template

import (
	"fmt"
	"os"
	"path"

	"gopkg.in/yaml.v3"
)

const TemplateDefinitionFile = "remaker.template.yaml"

type TemplateObj struct {
	Name       string      `yaml:"name"`
	Parameters []ParamType `yaml:"parameters"`
	Register   *Register   `yaml:"register,omitempty"`
}

func (t *TemplateObj) UnmarshalYAML(value *yaml.Node) error {
	var aux struct {
		Name       string      `yaml:"name"`
		Parameters []yaml.Node `yaml:"parameters"`
		Register   *Register   `yaml:"register"`
	}
	if err := value.Decode(&aux); err != nil {
		return fmt.Errorf("failed to decode aux: %v", err)
	}
	t.Name = aux.Name
	t.Parameters = []ParamType{}
	t.Register = aux.Register

	for _, node := range aux.Parameters {

		var field struct {
			Type string `yaml:"type"`
			Name string `yaml:"name"`
		}
		if err := node.Decode(&field); err != nil {
			return fmt.Errorf("failed to decode typefield: %v", err)
		}
		factory, ok := registerParams[field.Type]
		if !ok {
			return fmt.Errorf("type %q undefined in param %q", field.Type, field.Name)
		}
		var obj = factory()
		if err := node.Decode(obj); err != nil {
			return fmt.Errorf("failed in decode: %v", err)
		}
		t.Parameters = append(t.Parameters, obj)
	}
	return nil
}

// ReadTemplate read the template file based on origin template
func ReadTemplate(origin string) (*TemplateObj, []byte, error) {
	remakerTemplateContent, err := os.ReadFile(path.Join(origin, TemplateDefinitionFile))
	if err != nil {
		return nil, nil, err
	}
	return ReadTemplateByContent(remakerTemplateContent)
}

func ReadTemplateByContent(remakerTemplateContent []byte) (*TemplateObj, []byte, error) {
	var tpl TemplateObj
	if err := yaml.Unmarshal(remakerTemplateContent, &tpl); err != nil {
		return nil, nil, err
	}
	return &tpl, remakerTemplateContent, nil
}
