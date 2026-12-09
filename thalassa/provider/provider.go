package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/thalassa-cloud/client-go/pkg/client"
	"github.com/thalassa-cloud/client-go/thalassa"
)

const (
	defaultRetryCount   = 3
	defaultRetryWait    = 500 * time.Millisecond
	defaultRetryMaxWait = 5 * time.Second
)

func GetProvider(m any) ConfiguredProvider {
	p, ok := m.(ConfiguredProvider)
	if !ok {
		panic("invalid configured provider")
	}
	return p
}

type ConfiguredProvider struct {
	Client            thalassa.Client
	Organisation      string
	token             string
	accessToken       string
	apiEndpoint       string
	clientID          string
	clientSecret      string
	allowInsecureOIDC bool
	projectID         string
}

func ProviderConfigure(ctx context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
	token := d.Get("token").(string)
	accessToken := d.Get("access_token").(string)
	apiEndpoint := d.Get("api").(string)
	organisation := d.Get("organisation_id").(string)
	clientID := d.Get("client_id").(string)
	clientSecret := d.Get("client_secret").(string)
	allowInsecureOIDC := d.Get("allow_insecure_oidc").(bool)
	projectID := d.Get("project_id").(string)

	opts := baseClientOptions(apiEndpoint, organisation)

	hasAuth := false
	if token != "" {
		opts = append(opts, client.WithAuthPersonalToken(token))
		hasAuth = true
	}

	if accessToken != "" {
		opts = append(opts, client.WithToken(accessToken))
		hasAuth = true
	}

	if clientID != "" && clientSecret != "" {
		opts = append(opts, client.WithAuthOIDCInsecure(clientID, clientSecret, fmt.Sprintf("%s/oidc/token", apiEndpoint), allowInsecureOIDC))
		hasAuth = true
	}

	if projectID != "" {
		opts = append(opts, client.WithProject(projectID))
	}

	if !hasAuth {
		return nil, diag.FromErr(errors.New("no authentication method provided"))
	}

	internalClient, err := thalassa.NewClient(opts...)
	if err != nil {
		return nil, diag.FromErr(err)
	}

	return ConfiguredProvider{
		Client:            internalClient,
		Organisation:      organisation,
		token:             token,
		accessToken:       accessToken,
		apiEndpoint:       apiEndpoint,
		clientID:          clientID,
		clientSecret:      clientSecret,
		allowInsecureOIDC: allowInsecureOIDC,
		projectID:         projectID,
	}, nil
}

func GetClient(provider ConfiguredProvider, d *schema.ResourceData) (thalassa.Client, error) {
	organisation, err := getOrganisation(provider, d)
	if err != nil {
		return nil, err
	}

	opts := baseClientOptions(provider.apiEndpoint, organisation)

	hasAuth := false
	if provider.token != "" {
		opts = append(opts, client.WithAuthPersonalToken(provider.token))
		hasAuth = true
	}

	if provider.accessToken != "" {
		opts = append(opts, client.WithToken(provider.accessToken))
		hasAuth = true
	}

	if provider.clientID != "" && provider.clientSecret != "" {
		opts = append(opts, client.WithAuthOIDCInsecure(provider.clientID, provider.clientSecret, fmt.Sprintf("%s/oidc/token", provider.apiEndpoint), provider.allowInsecureOIDC))
		hasAuth = true
	}

	if provider.projectID != "" {
		opts = append(opts, client.WithProject(provider.projectID))
	}

	if !hasAuth {
		return nil, errors.New("no authentication method provided")
	}

	c, err := thalassa.NewClient(opts...)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// baseClientOptions configures shared API client defaults, including GET-only
// retries for transient transport failures such as connection resets.
func baseClientOptions(apiEndpoint, organisation string) []client.Option {
	return []client.Option{
		client.WithBaseURL(apiEndpoint),
		client.WithOrganisation(organisation),
		client.WithUserAgent("thalassa-cloud/terraform-provider-thalassa"),
		client.WithRetriesForMethods(defaultRetryCount, defaultRetryWait, defaultRetryMaxWait, http.MethodGet),
	}
}

func getOrganisation(provider ConfiguredProvider, d *schema.ResourceData) (string, error) {
	organisation := provider.Organisation
	orgFromState := d.Get("organisation_id")
	if orgFromState != nil {
		if o, ok := orgFromState.(string); ok {
			organisation = o
		}
	}
	if organisation != "" {
		return organisation, nil
	}
	if provider.Organisation != "" {
		return provider.Organisation, nil
	}
	return "", errors.New("organisation is not set")
}
