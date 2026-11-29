package gitlab

var (
	routeProjectsIDRepositoryBranches   = route("projects/%s/repository/branches")
	routeProjectsIDRepositoryBranchesID = route("projects/%s/repository/branches/%s")
)

func (s *BranchesService) ListBranches(pid any, opts *ListBranchesOptions, options ...RequestOptionFunc) ([]*Branch, *Response, error) {
	return do[[]*Branch](s.client,
		withPath(routeProjectsIDRepositoryBranches, ProjectID{pid}),
		withAPIOpts(opts),
	)
}

func (s *BranchesService) DeleteBranch(pid any, branch string, options ...RequestOptionFunc) (*Response, error) {
	_, resp, err := do[none](s.client,
		withMethod(http.MethodDelete),
		withPath(routeProjectsIDRepositoryBranchesID, ProjectID{pid}, branch),
		withRequestOpts(options...),
	)
	return resp, err
}

func (s *BranchesService) ProtectBranch(pid any, branch string, options ...RequestOptionFunc) (*Branch, *Response, error) {
	return do[*Branch](
		s.client,
		withPath(routeProjectsIDRepositoryBranchesID, ProjectID{pid}, branch),
		withMethod(http.MethodPut),
		withRequestOpts(options...),
	)
}
