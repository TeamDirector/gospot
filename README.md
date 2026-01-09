# gospot

Golang Hubspot CRM API Package


## Contribution

PRs are welcome

## Changelog

For release notes please consult the specific releases [here](https://github.com/TeamDirector/gospot/releases)

## Usage

### Installation

```shell
go get github.com/TeamDirector/gospot
```

### Importing

```go
 import "github.com/TeamDirector/gospot"
```

### Init Oauth Connection

Installation of a hubspot plugin and generation of the Oauth Code needs to be interactive by design.
Catch the code parameter if the Hubspot Installation Callback to the RedirectURI and perform:

```go
    initClient := gospot.NewInitClient(oauthConfig)
	
	token, err := initClient.ExchangeInitialCode(ctx, code)
	if err != nil {
		return err
	}

    storeToken(token)
```

Store this token, which includes a refresh token for future use
Token refresh and rotation are handled by this client.


### Call Endpoints

```go
    func createClient() {
        var oauthConfig = &oauth2.Config{
            ClientID:     "...",
            ClientSecret: "...",
            RedirectURL:  "yourInstallRedirectCallbackURI",
            Scopes:       []string{"..."},
            Endpoint: oauth2.Endpoint{
                TokenURL: "https://api.hubapi.com/oauth/v1/token",
            },
        }

        token := loadToken()
        clientID := "someIdentifier"

        client := gospot.NewClient(oauthConfig, token, &clientID, tokenRefreshCallback)

        // Fetch all companies incl. contacts and some properties. Full reference for supported propperties and associations here https://developers.hubspot.com/docs/guides/crm/understanding-the-crm
        results, err := client.FindMany(ctx, gospot.DataTypeCompanies, token, &gospot.FindManyParams{
            Properties:   &[]string{"address", "address2", "name", "domain", "city", "country", "zip", "state", "about_us"},
            Associations: &[]string{"contacts"},
        })
        if err != nil {
            panic(err)
        }

        HandleResults(results) // parse results to your needs
    }

    func tokenRefreshCallback(ctx context.Context, clientIdentifier *string, token *oauth2.Token) error {
        storeToken(token)
    }
```

## Features

Currently only Authentication and Fetching of CRM Data is supported.