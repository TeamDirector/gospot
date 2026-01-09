package gospot

import (
	"context"
	"time"

	"golang.org/x/oauth2"
)

func (c *Client) GetToken(ctx context.Context, token *oauth2.Token) (*oauth2.Token, error) {
	src := c.OauthConfig.TokenSource(ctx, token)
	src = oauth2.ReuseTokenSource(token, &refreshSource{
		src:                  src,
		clientIdentifier:     *c.ClientIdetifier,
		tokenRefreshCallback: c.TokenRefreshCallback,
	})

	return src.Token()
}

type refreshSource struct {
	clientIdentifier     string
	src                  oauth2.TokenSource
	tokenRefreshCallback TokenRefreshCallback
}

func (r *refreshSource) Token() (*oauth2.Token, error) {
	t, err := r.src.Token()
	if err != nil {
		return nil, err
	}

	if r.tokenRefreshCallback != nil {
		_ = r.tokenRefreshCallback(context.Background(), &r.clientIdentifier, normalize(t))
	}

	return t, nil
}

func (c *InitClient) ExchangeInitialCode(ctx context.Context, code string) (*oauth2.Token, error) {
	t, err := c.OauthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, err
	}
	return normalize(t), nil
}

func normalize(t *oauth2.Token) *oauth2.Token {
	t.Expiry = t.Expiry.Round(time.Second)
	return t
}
