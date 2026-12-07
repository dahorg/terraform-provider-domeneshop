package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceRecords() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to retrieve a list of DNS records.",

		ReadContext: dataSourceRecordsRead,

		Schema: map[string]*schema.Schema{
			"domain_id": {
				Description: "ID of the domain.",
				Type:        schema.TypeInt,
				Required:    true,
			},
			"host": {
				Description: "Only return records whose `host` field matches this string.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"type": {
				Description: "Only return records whose `type` field matches this string.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"records": {
				Description: "List of records.",
				Type:        schema.TypeList,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Description: "ID of the DNS record.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"host": {
							Description: "The host/subdomain the DNS record applies to.",
							Type:        schema.TypeString,
							Computed:    true,
						},
						"ttl": {
							Description: "TTL of DNS record in seconds.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"type": {
							Description: "The type of the record.",
							Type:        schema.TypeString,
							Computed:    true,
						},
						"data": {
							Description: "The value of the record.",
							Type:        schema.TypeString,
							Computed:    true,
						},
						"priority": {
							Description: "MX/SRV record priority, also known as preference. Lower values are usually preferred first, but this is not guaranteed.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"weight": {
							Description: "SRV record weight. Relevant if multiple records have same preference.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"port": {
							Description: "SRV record port. The port where the service is found.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"flags": {
							Description: "CAA record flags.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"tag": {
							Description: "CAA/DS record tag.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"alg": {
							Description: "DS record algorithm.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"digest": {
							Description: "DS record digest type.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"usage": {
							Description: "TLSA record certificate usage.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"selector": {
							Description: "TLSA record selector.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						"dtype": {
							Description: "TLSA record matching type.",
							Type:        schema.TypeInt,
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func dataSourceRecordsRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient).client
	auth := meta.(*apiClient).authContext(ctx)

	domainID := int32(d.Get("domain_id").(int))
	host := d.Get("host").(string)
	recordType := d.Get("type").(string)

	resp, _, err := client.DnsApi.GetRecords(auth, domainID).Host(host).Type_(recordType).Execute()
	if err.Error() != "" {
		return diag.Errorf("error getting DNS records (domain ID: %d): %s %s", domainID, err.Error(), err.Body())
	}

	var records []interface{}
	for _, v := range resp {
		record := map[string]interface{}{
			"id":   v.GetId(),
			"host": v.GetHost(),
			"ttl":  v.GetTtl(),
			"type": v.GetType(),
			"data": v.GetData(),
		}
		for field, value := range flattenRecordFields(v) {
			record[field] = value
		}
		records = append(records, record)
	}

	d.Set("records", records)

	id := fmt.Sprintf("%v", records)
	d.SetId(fmt.Sprintf("%d", schema.HashString(id)))

	return nil
}
