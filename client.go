package mlflow

// Client is an MLflow tracking and model registry REST client.
//
// The concrete fields (base URL, HTTP client, auth) are added with the options
// and transport work (MLF-05, MLF-06).
type Client struct{}

// New constructs an MLflow Client with default configuration.
//
// Options are added in a later change (MLF-05); until then New takes none.
func New() (*Client, error) {
	return &Client{}, nil
}
