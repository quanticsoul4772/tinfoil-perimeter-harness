package drive

const basePath = "https://www.googleapis.com/drive/v2/"

func (c *FilesTouchCall) doRequest(alt string) (*http.Response, error) {
	urls := googleapi.ResolveRelative(c.s.BasePath, "files/{fileId}/touch")
	req, err := http.NewRequest("POST", urls, body)
	return gensupport.SendRequest(c.ctx_, c.s.client, req)
}
