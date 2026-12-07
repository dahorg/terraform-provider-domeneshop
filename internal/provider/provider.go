package provider

import (
	"context"

	cleanhttp "github.com/hashicorp/go-cleanhttp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/logging"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/innovationnorway/go-domeneshop/api/v0/domeneshop"
)

func New(version string) func() *schema.Provider {
	return func() *schema.Provider {
		p := &schema.Provider{
			Schema: map[string]*schema.Schema{
				"token": {
					Type:        schema.TypeString,
					Required:    true,
					Sensitive:   true,
					DefaultFunc: schema.EnvDefaultFunc("DOMENESHOP_TOKEN", nil),
					Description: "A Domeneshop API token. This can also be set with the `DOMENESHOP_TOKEN` environment variable.",
				},
				"secret": {
					Type:        schema.TypeString,
					Required:    true,
					Sensitive:   true,
					DefaultFunc: schema.EnvDefaultFunc("DOMENESHOP_SECRET", nil),
					Description: "A Domeneshop API secret. This can also be set with the `DOMENESHOP_SECRET` environment variable.",
				},
			},
			DataSourcesMap: map[string]*schema.Resource{
				"domeneshop_domain":   dataSourceDomain(),
				"domeneshop_domains":  dataSourceDomains(),
				"domeneshop_forward":  dataSourceForward(),
				"domeneshop_forwards": dataSourceForwards(),
				"domeneshop_record":   dataSourceRecord(),
				"domeneshop_records":  dataSourceRecords(),
			},
			ResourcesMap: map[string]*schema.Resource{
				"domeneshop_forward": resourceForward(),
				"domeneshop_record":  resourceRecord(),
			},
		}

		p.ConfigureContextFunc = configure(version, p)

		return p
	}
}

type apiClient struct {
	client *domeneshop.APIClient
	token  string
	secret string
}

// authContext derives a request context from the given Terraform operation
// context, so that cancellation and timeouts propagate to API calls.
func (c *apiClient) authContext(ctx context.Context) context.Context {
	// With the HTTP Basic Auth authentication method,
	// the token is the username, and the secret is the password.
	// See https://api.domeneshop.no/docs/#section/Authentication/basicAuth
	return context.WithValue(ctx, domeneshop.ContextBasicAuth, domeneshop.BasicAuth{
		UserName: c.token,
		Password: c.secret,
	})
}

func configure(version string, p *schema.Provider) func(context.Context, *schema.ResourceData) (interface{}, diag.Diagnostics) {
	return func(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
		config := domeneshop.NewConfiguration()
		config.UserAgent = p.UserAgent("terraform-provider-domeneshop", version)
		config.HTTPClient = cleanhttp.DefaultClient()
		config.HTTPClient.Transport = logging.NewTransport("Domeneshop", config.HTTPClient.Transport)

		client := domeneshop.NewAPIClient(config)
		return &apiClient{
			client: client,
			token:  d.Get("token").(string),
			secret: d.Get("secret").(string),
		}, nil
	}
}
