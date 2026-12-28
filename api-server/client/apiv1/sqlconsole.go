package apiv1

type SQLQueryRequest struct {
	Query string `json:"query" minLength:"1"`
}

type SQLQueryResponse struct {
	// Columns is empty for a statement that returns no rows.
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
	// Truncated is set when the query had more rows than were returned.
	Truncated bool `json:"truncated"`
}
