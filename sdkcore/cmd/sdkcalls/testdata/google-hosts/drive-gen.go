package drive

const basePath = "https://www.googleapis.com/drive/v3/"

func (c *AboutGetCall) doRequest(alt string) (*http.Response, error) {
	var body io.Reader = nil
	urls := googleapi.ResolveRelative(c.s.BasePath, "about")
	urls += "?" + c.urlParams_.Encode()
	req, err := http.NewRequest("GET", urls, body)
	return gensupport.SendRequest(c.ctx_, c.s.client, req)
}

func (c *FilesDeleteCall) doRequest(alt string) (*http.Response, error) {
	urls := googleapi.ResolveRelative(c.s.BasePath, "files/{fileId}")
	req, err := http.NewRequest("DELETE", urls, body)
	return gensupport.SendRequest(c.ctx_, c.s.client, req)
}
