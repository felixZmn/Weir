package icon

import (
	"context"

	"github.com/felix/weir/internal/fetch"
)

// ClientGetter adapts the operator fetch client.
type ClientGetter struct {
	Client *fetch.Client
}

func (g ClientGetter) Get(ctx context.Context, rawURL string) ([]byte, error) {
	if g.Client == nil {
		return nil, errNotPicture
	}
	res, err := g.Client.Get(ctx, rawURL, "", "")
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}
