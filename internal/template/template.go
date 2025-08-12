package template

import (
	"fmt"
	"os"
	"path"

	"gopkg.in/yaml.v3"
)

type TemplateObj struct {
	Name       string               `yaml:"name"`
	Parameters map[string]ParamType `yaml:"parameters"`
}

type ParamType interface {
	GetTitle() string
	GetType() string
	IsRequired() bool
	Render() (string, error)
}

type DefaultParam struct {
	Type     string `yaml:"type"`
	Required bool   `yaml:"required"`
	Title    string `yaml:"title"`
}

func (t *TemplateObj) UnmarshalYAML(value *yaml.Node) error {
	var aux struct {
		Name       string               `yaml:"name"`
		Parameters map[string]yaml.Node `yaml:"parameters"`
	}
	if err := value.Decode(&aux); err != nil {
		return err
	}
	t.Name = aux.Name
	t.Parameters = make(map[string]ParamType)

	for key, node := range aux.Parameters {

		var typeField struct {
			Type string `yaml:"type"`
		}
		if err := node.Decode(&typeField); err != nil {
			return err
		}

		switch typeField.Type {
		case "string":
			var sp StringParam
			if err := node.Decode(&sp); err != nil {
				return err
			}
			t.Parameters[key] = &sp
		case "select":
			var sp SelectParam
			if err := node.Decode(&sp); err != nil {
				return err
			}
			t.Parameters[key] = &sp
		case "checkbox":
			var sp CheckParam
			if err := node.Decode(&sp); err != nil {
				return err
			}
			t.Parameters[key] = &sp
		default:
			return fmt.Errorf("type %q undefined in param %q", typeField.Type, key)
		}
	}
	return nil
}

// ReadTemplate read the template file based on origin template
func ReadTemplate(origin string) (*TemplateObj, error) {
	remakerTemplateContent, err := os.ReadFile(path.Join(origin, ".remaker.yaml"))
	if err != nil {
		return nil, err
	}
	var tpl TemplateObj
	if err := yaml.Unmarshal(remakerTemplateContent, &tpl); err != nil {
		return nil, err
	}
	return &tpl, nil

}
