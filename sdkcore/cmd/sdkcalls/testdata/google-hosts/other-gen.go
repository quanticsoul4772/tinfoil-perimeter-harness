package other

const basePath = "https://unrelated.googleapis.com/other/v1/"

func (c *ThingsListCall) doRequest(alt string) (*http.Response, error) {
	urls := googleapi.ResolveRelative(c.s.BasePath, "things")
	req, err := http.NewRequest("GET", urls, body)
	return gensupport.SendRequest(c.ctx_, c.s.client, req)
}
