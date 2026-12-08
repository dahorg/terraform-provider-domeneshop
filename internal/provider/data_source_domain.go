package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/innovationnorway/go-domeneshop/api/v0/domeneshop"
)

func dataSourceDomain() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to retrieve information about a domain, either by its ID or by its exact name.",

		ReadContext: dataSourceDomainRead,

		Schema: map[string]*schema.Schema{
			"domain_id": {
				Description:  "ID of the domain. Exactly one of `domain_id` and `domain` must be set.",
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"domain_id", "domain"},
			},
			"domain": {
				Description: "Name of the domain, e.g. `example.com`. Matched exactly (case-insensitive), " +
					"unlike the substring filter of `domeneshop_domains`. Exactly one of `domain_id` and `domain` must be set.",
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"domain_id", "domain"},
			},
			"expiry_date": {
				Description: "Expiry date.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"registered_date": {
				Description: "Registered date.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"renew": {
				Description: "Whether the domain should be renewed.",
				Type:        schema.TypeBool,
				Computed:    true,
			},
			"registrant": {
				Description: "Name of the registrant.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"status": {
				Description: "Domain status.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"nameservers": {
				Description: "List of nameservers.",
				Type:        schema.TypeList,
				Computed:    true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"services": {
				Description: "Domain services.",
				Type:        schema.TypeList,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"registrar": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"dns": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"email": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"webhotel": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceDomainRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient).client
	auth := meta.(*apiClient).authContext(ctx)

	var resp domeneshop.Domain

	if v, ok := d.GetOk("domain_id"); ok {
		domainID := int32(v.(int))

		domain, _, err := client.DomainsApi.GetDomain(auth, domainID).Execute()
		if err.Error() != "" {
			return diag.Errorf("error getting domain (ID: %d): %s %s", domainID, err.Error(), err.Body())
		}
		resp = domain
	} else {
		name := d.Get("domain").(string)

		// The API filter matches substrings, so narrow the result down to
		// the domain with exactly this name.
		domains, _, err := client.DomainsApi.GetDomains(auth).Domain(name).Execute()
		if err.Error() != "" {
			return diag.Errorf("error getting domains matching %q: %s %s", name, err.Error(), err.Body())
		}

		domain, findErr := findDomainByName(domains, name)
		if findErr != nil {
			return diag.FromErr(findErr)
		}
		resp = domain
	}

	d.Set("domain_id", resp.GetId())
	d.Set("domain", resp.GetDomain())
	d.Set("expiry_date", resp.GetExpiryDate())
	d.Set("registered_date", resp.GetRegisteredDate())
	d.Set("renew", resp.GetRenew())
	d.Set("registrant", resp.GetRegistrant())
	d.Set("status", resp.GetStatus())
	d.Set("nameservers", resp.GetNameservers())

	var services []interface{}
	if resp.HasServices() {
		services = append(services, map[string]interface{}{
			"registrar": resp.Services.GetRegistrar(),
			"dns":       resp.Services.GetDns(),
			"email":     resp.Services.GetEmail(),
			"webhotel":  resp.Services.GetWebhotel(),
		})
	}
	d.Set("services", services)

	d.SetId(strconv.Itoa(int(resp.GetId())))

	return nil
}

// findDomainByName returns the domain whose name equals name, ignoring case
// and a trailing dot. It fails if there is no such domain, or more than one.
func findDomainByName(domains []domeneshop.Domain, name string) (domeneshop.Domain, error) {
	want := normalizeDomainName(name)

	var matches []domeneshop.Domain
	for _, domain := range domains {
		if normalizeDomainName(domain.GetDomain()) == want {
			matches = append(matches, domain)
		}
	}

	switch len(matches) {
	case 0:
		return domeneshop.Domain{}, fmt.Errorf("no domain named %q found in this Domeneshop account", name)
	case 1:
		return matches[0], nil
	default:
		return domeneshop.Domain{}, fmt.Errorf("found %d domains named %q; use domain_id instead", len(matches), name)
	}
}

func normalizeDomainName(name string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(name)), ".")
}
