package apiv1

import "net/http"

// ListRepos lists the GitHub repositories the signed-in user can start work on.
var ListRepos = Operation[RepoListInput, RepoListOutput]{ID: "list-repos", Method: http.MethodGet, Path: "/repos"}

type RepoListInput struct {
	// Session is the browser's GitHub sign-in; without one the answer is 401.
	Session string `cookie:"goop_session"`
}

type RepoListOutput struct {
	Body RepoListResponse
}

type RepoListResponse struct {
	// Repos are owner/name strings.
	Repos []string `json:"repos"`
}
