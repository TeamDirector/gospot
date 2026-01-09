package gospot

import (
	"context"

	"github.com/go-resty/resty/v2"
	"golang.org/x/oauth2"
)

type TokenRefreshCallback func(ctx context.Context, clientIdentifier *string, token *oauth2.Token) error

type Client struct {
	Server string

	// Doer for performing requests
	RestyClient *resty.Client

	OauthConfig *oauth2.Config

	OauthToken *oauth2.Token

	// Function called, when a token is fetched or refreshed so the using library can store the new refresh_token for furure use. The optional ClientIdentifier, for the using library to know which client called the function
	// Returns
	// error - any errors the Function passed in returned
	TokenRefreshCallback TokenRefreshCallback

	ClientIdetifier *string
}

type InitClient struct {
	Server      string
	OauthConfig *oauth2.Config
}

type DataType string

const (
	DataTypeContacts  DataType = "contacts"
	DataTypeCompanies DataType = "companies"
	DataTypeProjects  DataType = "projects"
	DataTypeDeals     DataType = "deals"
)

// APIError holds message and statusCode for api errors
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// Error stringifies the APIError
func (apiError APIError) Error() string {
	return apiError.Message
}

type ManyResponse struct {
	Results []*Result `json:"results"`
	Paging  *Paging   `json="paging,omitempty"`
}

type OneResponse = Result

type Paging struct {
	Next PagingNext `json:"next"`
	Prev PagingPrev `json:"prev"`
}
type PagingNext struct {
	After string `json:"after"`
	Link  string `json:"link"`
}
type PagingPrev struct {
	Before string `json:"before"`
	Link   string `json:"link"`
}

type Result struct {
	Archived              bool                          `json:"archived"`
	CreatedAt             string                        `json:"createdAt"`
	Id                    string                        `json:"id"`
	Properties            map[string]string             `json:"properties"`
	UpdatedAt             string                        `json:"updatedAt"`
	ArchivedAt            string                        `json:"archivedAt"`
	Associations          map[string]AssociationResults `json:"associations"`
	ObjectWriteTraceId    string                        `json:"objectWriteTraceId"`
	PropertiesWithHistory map[string]string             `json:"propertiesWithHistory"`
	Url                   string                        `json:"url"`
}

type FindManyParams struct {
	After                 *string   `json:"after,omitempty" url:"after,omitempty"`
	Archived              *bool     `json:"archived,string,omitempty" json:"url,string,omitempty"`
	Associations          *[]string `json:"associations,omitempty" url:"associations,omitempty"`
	Limit                 *int      `json:"limit,string,omitempty" json:"url,string,omitempty"`
	Properties            *[]string `json:"properties,omitempty" url:"properties,omitempty"`
	PropertiesWithHistory *[]string `json:"propertiesWithHistory,omitempty" url:"propertiesWithHistory,omitempty"`
}

type AssociationResults struct {
	Results []AssociationResult `json:"results"`
}
type AssociationResult struct {
	Id   string `json:"id"`
	Type string `json:"type"`
}

type FindOneParams struct {
	Archived              *bool     `json:"archived,omitempty" url:"archived,omitempty"`
	Associations          *[]string `json:"associations,omitempty" url:"associations,omitempty"`
	IdProperty            *string   `json:"idProperty,omitempty" url:"idProperty,omitempty"`
	Properties            *[]string `json:"properties,omitempty" url:"properties,omitempty"`
	PropertiesWithHistory *[]string `json:"propertiesWithHistory,omitempty" url:"propertiesWithHistory,omitempty"`
}
