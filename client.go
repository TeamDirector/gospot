package gospot

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/google/go-querystring/query"
	"golang.org/x/oauth2"
)

///////////////////////
// Vars
///////////////////////

const (
	urlSeparator string = "/"
)

///////////////////////
// Erorrs
///////////////////////

func checkForError(resp *resty.Response, err error, errMessage string) error {
	if err != nil {
		return &APIError{
			Code:    0,
			Message: WrapError(err, errMessage).Error(),
			Type:    "unknown",
		}
	}

	if resp == nil {
		return &APIError{
			Code:    0,
			Message: "empty response",
			Type:    "empty response",
		}
	}

	if resp.IsError() {
		var errorResponse ErrorResponse
		err2 := json.Unmarshal(resp.Body(), &errorResponse)
		if err2 != nil {
			return err2
		}

		return &APIError{
			Code:    resp.StatusCode(),
			Message: errorResponse.Message,
			Type:    errorResponse.Category,
		}
	}

	return nil
}

func WrapError(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("...%w...", err, message)
}

// ErrorResponse is a model of an error response
type ErrorResponse struct {
	Status        string `json:"status,omitempty"`
	Message       string `json:"message,omitempty"`
	CorrelationId string `json:"correlationId,omitempty"`
	Category      string `json:"category,omitempty"`
}

// String returns a string representation of an error
func (e ErrorResponse) String() string {
	var res strings.Builder
	if len(e.Category) > 0 {
		res.WriteString(e.Category)
	}
	if len(e.Message) > 0 {
		if res.Len() > 0 {
			res.WriteString(": ")
		}
		res.WriteString(e.Message)
	}
	return res.String()
}

// NotEmpty validates that error is not emptyp
func (e ErrorResponse) NotEmpty() bool {
	return len(e.Category) > 0 || len(e.Message) > 0 || len(e.Status) > 0
}

///////////////////////
// Client
///////////////////////

// Creates a new Client, with reasonable defaults
func NewInitClient(oauthConfig *oauth2.Config) *InitClient {
	// create a client with sane default values
	client := InitClient{
		Server:      "https://api.hubspot.com",
		OauthConfig: oauthConfig,
	}
	return &client
}

// Creates a new Client, with reasonable defaults
func NewClient(oauthConfig *oauth2.Config, oAuthToken *oauth2.Token, clientIdentifier *string, tokenRefreshCallback TokenRefreshCallback) *Client {
	// create a client with sane default values
	client := Client{
		Server:               "https://api.hubspot.com",
		RestyClient:          resty.New(),
		OauthConfig:          oauthConfig,
		OauthToken:           oAuthToken,
		ClientIdetifier:      clientIdentifier,
		TokenRefreshCallback: tokenRefreshCallback,
	}
	// if config != nil {
	// 	client.Config = *config
	// } else {
	// 	client.Config = DefaultConfig
	// }
	return &client
}

// GetRequest returns a request for calling endpoints.
func (c *Client) GetRequest(ctx context.Context) *resty.Request {
	var err ErrorResponse
	return c.RestyClient.R().
		SetContext(ctx).
		SetError(&err)
}

func (c *Client) GetRequestWithBearerAuth(ctx context.Context, token string) *resty.Request {
	return c.GetRequest(ctx).
		SetAuthToken(token).
		SetHeader("Content-Type", "application/json")
}

func (c *Client) GetAPIURL(path ...string) string {
	path = append([]string{c.Server, "crm", "v3"}, path...)
	return makeURL(path...)
}

///////////////////////
// Functions
///////////////////////

func (c *Client) FindMany(ctx context.Context, dataType DataType, currentToken *oauth2.Token, params *FindManyParams) ([]*Result, error) {
	return c.fetchPagination(ctx, []*Result{}, dataType, currentToken, c.GetAPIURL("objects", string(dataType)), params)
}

func (c *Client) FindOne(ctx context.Context, dataType DataType, currentToken *oauth2.Token, id string, params *FindOneParams) (*Result, error) {
	var errMessage string = "could not find one of " + string(dataType)

	var response OneResponse
	queryParams, err := query.Values(params)
	if err != nil {
		return nil, WrapError(err, errMessage)
	}

	token, err := c.GetToken(ctx, currentToken)
	if err != nil {
		return nil, err
	}

	resp, err := c.GetRequestWithBearerAuth(ctx, token.AccessToken).
		SetQueryParamsFromValues(queryParams).
		SetResult(&response).
		Get(c.GetAPIURL("objects", string(dataType), id))

	fmt.Println("resp", resp)

	if err := checkForError(resp, err, errMessage); err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *Client) fetchPagination(ctx context.Context, last []*Result, dataType DataType, currentToken *oauth2.Token, url string, params *FindManyParams) ([]*Result, error) {
	var errMessage string = "could not find many of " + string(dataType)

	var response ManyResponse
	queryParams, err := query.Values(params)
	if err != nil {
		return nil, WrapError(err, errMessage)
	}

	token, err := c.GetToken(ctx, currentToken)
	if err != nil {
		return nil, err
	}

	resp, err := c.GetRequestWithBearerAuth(ctx, token.AccessToken).
		SetQueryParamsFromValues(queryParams).
		SetResult(&response).
		Get(url)

	if err := checkForError(resp, err, errMessage); err != nil {
		return nil, err
	}

	last = append(last, response.Results...)

	if response.Paging != nil {
		return c.fetchPagination(ctx, last, dataType, currentToken, response.Paging.Next.Link, params)
	}

	return last, nil
}

///////////////////////
// Utils
///////////////////////

func makeURL(path ...string) string {
	return strings.Join(path, urlSeparator)
}
