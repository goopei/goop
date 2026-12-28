package apiv1

import (
	"net/http"
	"time"
)

var (
	// CreateThread starts an activity: a kind and that kind's complete inputs.
	CreateThread = Operation[ThreadCreateInput, ThreadCreateOutput]{ID: "create-thread", Method: http.MethodPost, Path: "/threads"}
	GetThread    = Operation[ThreadGetInput, ThreadGetOutput]{ID: "get-thread", Method: http.MethodGet, Path: "/threads/{id}"}
	// ListThreads lists the signed-in user's threads, newest first.
	ListThreads = Operation[ThreadListInput, ThreadListOutput]{ID: "list-threads", Method: http.MethodGet, Path: "/threads"}
)

type ThreadListInput struct{}

type ThreadListOutput struct {
	Body ThreadListResponse
}

type ThreadListResponse struct {
	Threads []ThreadGetResponse `json:"threads"`
}

type ThreadCreateInput struct {
	Body ThreadCreateRequest
}

type ThreadCreateRequest struct {
	Kind string `json:"kind" minLength:"1"`
	// Inputs must match the kind's own schema; anything else is refused with 422.
	Inputs map[string]any `json:"inputs"`
}

type ThreadCreateOutput struct {
	Body ThreadGetResponse
}

type ThreadGetInput struct {
	ID string `path:"id"`
}

type ThreadGetOutput struct {
	Body ThreadGetResponse
}

type ThreadGetResponse struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	// Data belongs to the kind: for a new thread, the inputs it was started with.
	Data      map[string]any `json:"data"`
	CreatedAt time.Time      `json:"created_at"`
}
