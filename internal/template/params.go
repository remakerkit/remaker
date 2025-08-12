package template

func RenderParams(params map[string]ParamType) map[string]string {
	var response = map[string]string{}
	for n, v := range params {
		result, err := v.Render()
		if err != nil {
			continue
		}
		response[n] = result
	}
	return response
}
