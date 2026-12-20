package mlflow

import "context"

// pageFetcher returns the items and next-page token for a single page. An empty
// next token means the last page.
type pageFetcher[T any] func(ctx context.Context, pageToken string) (items []T, nextToken string, err error)

// collect drains every page from fetch, starting with an empty token, and
// concatenates the items. It stops when the token is empty, when the token
// stops advancing, or when the server returns an empty page — all three guard
// against a broken server that ignores the page token.
func collect[T any](ctx context.Context, fetch pageFetcher[T]) ([]T, error) {
	var all []T
	token := ""
	for {
		items, next, err := fetch(ctx, token)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == "" || next == token || len(items) == 0 {
			return all, nil
		}
		token = next
	}
}
