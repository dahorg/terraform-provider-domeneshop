package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/innovationnorway/go-domeneshop/api/v0/domeneshop"
)

func resourceRecord() *schema.Resource {
	return &schema.Resource{
		Description: "Use this resource to create and manage DNS records.",

		CreateContext: resourceRecordCreate,
		ReadContext:   resourceRecordRead,
		UpdateContext: resourceRecordUpdate,
		DeleteContext: resourceRecordDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceRecordImport,
		},

		Schema: map[string]*schema.Schema{
			"domain_id": {
				Description: "ID of the domain.",
				Type:        schema.TypeInt,
				Required:    true,
				ForceNew:    true,
			},
			"host": {
				Description: "The host/subdomain the DNS record applies to.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"type": {
				Description:      "The type of the record, in upper case. Possible values are: `A`, `AAAA`, `ANAME`, `CAA`, `CNAME`, `DS`, `MX`, `NS`, `SRV`, `TLSA`, `TXT`.",
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice(recordTypes, false)),
			},
			"data": {
				Description: "The value of the record.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"ttl": {
				Description:      "TTL of DNS record in seconds. Must be a multiple of 60.",
				Type:             schema.TypeInt,
				Optional:         true,
				Computed:         true,
				ValidateDiagFunc: validation.ToDiagFunc(validation.All(validation.IntAtLeast(60), validation.IntDivisibleBy(60))),
			},
			"priority": {
				Description: "MX/SRV record priority, also known as preference. Lower values are usually preferred first, but this is not guaranteed",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"weight": {
				Description: "SRV record weight. Relevant if multiple records have same preference.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"port": {
				Description: "SRV record port. The port where the service is found.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"flags": {
				Description: "CAA record flags.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"tag": {
				Description: "CAA/DS record tag.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"alg": {
				Description: "DS record algorithm.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"digest": {
				Description: "DS record digest type.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"usage": {
				Description: "TLSA record certificate usage.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"selector": {
				Description: "TLSA record selector.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
			"dtype": {
				Description: "TLSA record matching type.",
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
			},
		},
	}
}

// recordTypes are the DNS record types supported by the Domeneshop API. The
// API returns them in upper case, so other spellings would cause a permanent
// diff (and, since type forces a new resource, a replacement on every apply).
var recordTypes = []string{"A", "AAAA", "ANAME", "CAA", "CNAME", "DS", "MX", "NS", "SRV", "TLSA", "TXT"}

// recordTypeFields lists the type-specific fields that apply to each record
// type. These are always sent to the API (including zero values, such as an
// MX priority of 0), and always read back so that out-of-band changes are
// detected.
var recordTypeFields = map[string][]string{
	"MX":   {"priority"},
	"SRV":  {"priority", "weight", "port"},
	"CAA":  {"flags", "tag"},
	"DS":   {"tag", "alg", "digest"},
	"TLSA": {"usage", "selector", "dtype"},
}

func expandRecord(d *schema.ResourceData) domeneshop.DNSRecord {
	record := domeneshop.DNSRecord{
		Host: d.Get("host").(string),
		Type: d.Get("type").(string),
		Data: d.Get("data").(string),
	}

	if v, ok := d.GetOk("ttl"); ok {
		record.SetTtl(int32(v.(int)))
	}

	for _, field := range recordTypeFields[strings.ToUpper(record.Type)] {
		v := strconv.Itoa(d.Get(field).(int))
		switch field {
		case "priority":
			record.SetPriority(v)
		case "weight":
			record.SetWeight(v)
		case "port":
			record.SetPort(v)
		case "flags":
			record.SetFlags(v)
		case "tag":
			record.SetTag(v)
		case "alg":
			record.SetAlg(v)
		case "digest":
			record.SetDigest(v)
		case "usage":
			record.SetUsage(v)
		case "selector":
			record.SetSelector(v)
		case "dtype":
			record.SetDtype(v)
		}
	}

	return record
}

// flattenRecordFields returns the type-specific fields of a DNS record as
// integers. Fields not returned by the API are reported as 0.
func flattenRecordFields(record domeneshop.DNSRecord) map[string]int {
	values := map[string]string{
		"priority": record.GetPriority(),
		"weight":   record.GetWeight(),
		"port":     record.GetPort(),
		"flags":    record.GetFlags(),
		"tag":      record.GetTag(),
		"alg":      record.GetAlg(),
		"digest":   record.GetDigest(),
		"usage":    record.GetUsage(),
		"selector": record.GetSelector(),
		"dtype":    record.GetDtype(),
	}

	result := make(map[string]int, len(values))
	for k, v := range values {
		i, _ := strconv.Atoi(v)
		result[k] = i
	}

	return result
}

func resourceRecordCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient).client
	auth := meta.(*apiClient).authContext(ctx)

	domainID := int32(d.Get("domain_id").(int))

	resp, _, err := client.DnsApi.CreateRecord(auth, domainID).DNSRecord(expandRecord(d)).Execute()
	if err.Error() != "" {
		return diag.Errorf("error creating DNS record: %s %s", err.Error(), err.Body())
	}

	d.SetId(strconv.Itoa(int(resp.GetId())))

	return resourceRecordRead(ctx, d, meta)
}

func resourceRecordRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient).client
	auth := meta.(*apiClient).authContext(ctx)

	domainID := int32(d.Get("domain_id").(int))
	recordID, convErr := strconv.Atoi(d.Id())
	if convErr != nil {
		return diag.Errorf("error parsing DNS record ID %q: %s", d.Id(), convErr)
	}

	resp, r, err := client.DnsApi.GetRecord(auth, domainID, int32(recordID)).Execute()
	if err.Error() != "" {
		if r != nil && r.StatusCode == 404 {
			d.SetId("")
			return nil
		}

		return diag.Errorf("error getting DNS record (ID: %d): %s %s", recordID, err.Error(), err.Body())
	}

	d.Set("host", resp.GetHost())
	d.Set("type", resp.GetType())
	d.Set("data", resp.GetData())
	d.Set("ttl", resp.GetTtl())

	for field, value := range flattenRecordFields(resp) {
		// The keys come from flattenRecordFields, which only returns schema fields.
		//lintignore:R001
		d.Set(field, value)
	}

	return nil
}

func resourceRecordUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient).client
	auth := meta.(*apiClient).authContext(ctx)

	domainID := int32(d.Get("domain_id").(int))
	recordID, convErr := strconv.Atoi(d.Id())
	if convErr != nil {
		return diag.Errorf("error parsing DNS record ID %q: %s", d.Id(), convErr)
	}

	_, err := client.DnsApi.ModifyRecord(auth, domainID, int32(recordID)).DNSRecord(expandRecord(d)).Execute()
	if err.Error() != "" {
		return diag.Errorf("error updating DNS record (ID: %d): %s %s", recordID, err.Error(), err.Body())
	}

	return resourceRecordRead(ctx, d, meta)
}

func resourceRecordDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient).client
	auth := meta.(*apiClient).authContext(ctx)

	domainID := int32(d.Get("domain_id").(int))
	recordID, _ := strconv.Atoi(d.Id())

	_, err := client.DnsApi.DeleteRecord(auth, domainID, int32(recordID)).Execute()
	if err.Error() != "" {
		return diag.Errorf("error deleting DNS record (ID: %d): %s %s", recordID, err.Error(), err.Body())
	}

	return nil
}

func resourceRecordImport(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	s := strings.Split(d.Id(), "/")
	if len(s) != 2 {
		return nil, fmt.Errorf("error importing DNS record: Expected domain_id/record_id, got %s", d.Id())
	}

	domainID, err := strconv.Atoi(s[0])
	if err != nil {
		return nil, fmt.Errorf("error importing DNS record: Expected domain_id to be integer, got %s", s[0])
	}

	if _, err := strconv.Atoi(s[1]); err != nil {
		return nil, fmt.Errorf("error importing DNS record: Expected record_id to be integer, got %s", s[1])
	}

	d.Set("domain_id", domainID)
	d.SetId(s[1])

	return []*schema.ResourceData{d}, nil
}
