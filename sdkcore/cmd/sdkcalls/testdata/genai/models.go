package genai

func (m Models) generateContent(ctx context.Context, model string, contents []*Content, config *GenerateContentConfig) (*GenerateContentResponse, error) {
	var path string
	path, err = InternalFormatMap("{model}:generateContent", urlParams)
	if err != nil {
		return nil, err
	}
	responseMap, err = sendRequest(ctx, m.apiClient, path, http.MethodPost, body, httpOptions)
	return response, err
}

func (f Files) get(ctx context.Context, name string) (*File, error) {
	path, err = InternalFormatMap("files/{file}", urlParams)
	responseMap, err = sendRequest(ctx, f.apiClient, path, http.MethodGet, body, httpOptions)
	return response, err
}
