package template

type ParamType interface {
	GetName() string
	GetTitle() string
	GetType() string
	IsRequired() bool
	Render() (string, error)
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

func RenderParams(params []ParamType) (map[string]string, error) {
	var response = map[string]string{}
	for _, v := range params {
		result, err := v.Render()
		if err != nil {
			return nil, err
		}
		response[v.GetName()] = result
	}
	return response, nil
}
