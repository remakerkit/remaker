package template

import "github.com/charmbracelet/huh"

type ParamType interface {
	GetName() string
	GetTitle() string
	GetType() string
	IsRequired() bool
	Render(key string) huh.Field
}

type DefaultParam struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Required bool   `yaml:"required"`
	Title    string `yaml:"title"`
}

var registerParams = map[string]func() ParamType{
	"string":  func() ParamType { return &StringParam{} },
	"select":  func() ParamType { return &SelectParam{} },
	"boolean": func() ParamType { return &BooleanParam{} },
}

func RenderParams(params []ParamType) (map[string]any, error) {
	var response = map[string]any{}
	var fields = []huh.Field{}
	for _, v := range params {
		field := v.Render(v.GetName())
		fields = append(fields, field)
	}
	form := huh.NewForm(
		huh.NewGroup(
			fields...,
		),
	)
	if err := form.Run(); err != nil {
		return nil, err
	}
	for _, v := range params {
		response[v.GetName()] = form.Get(v.GetName())
	}
	return response, nil
}
