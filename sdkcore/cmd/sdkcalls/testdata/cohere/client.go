package client

func (c *Client) Chat(ctx context.Context, request *v2.ChatRequest, opts ...option.RequestOption) (*v2.ChatResponse, error) {
	endpointURL := baseURL+"/v2/chat"
	headers := internal.MergeHeaders(c.header.Clone(), options.ToHeader())
	var response *v2.ChatResponse
	if err := c.caller.Call(
		ctx,
		&internal.CallParams{
			URL:     endpointURL,
			Method:  http.MethodPost,
		},
	); err != nil {
		return nil, err
	}
	return response, nil
}
