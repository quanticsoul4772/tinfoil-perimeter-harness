package customerio

func (c *CustomerIO) Identify(customerID string, attributes map[string]interface{}) error {
	return c.request(context.Background(), "PUT",
		fmt.Sprintf("%s/api/v1/customers/%s", c.URL, url.PathEscape(customerID)),
		attributes)
}

func (c *APIClient) SendEmail(ctx context.Context, req *SendEmailRequest) (*SendEmailResponse, error) {
	body, statusCode, err := c.doRequest(ctx, "POST", "/v1/send/email", req)
	return nil, err
}
