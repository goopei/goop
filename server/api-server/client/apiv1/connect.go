package apiv1

type ConnectionGetResponse struct {
	Service string `json:"service"`
	// Account is the user's name on the service.
	Account string `json:"account"`
}
