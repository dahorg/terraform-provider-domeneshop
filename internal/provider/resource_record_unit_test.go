package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/innovationnorway/go-domeneshop/api/v0/domeneshop"
)

func TestExpandRecord_ZeroValuesAreSent(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceRecord().Schema, map[string]interface{}{
		"domain_id": 1,
		"host":      "@",
		"type":      "MX",
		"data":      "mail.example.com",
		"priority":  0,
	})

	record := expandRecord(d)

	if v, ok := record.GetPriorityOk(); !ok || *v != "0" {
		t.Fatalf("expected MX priority 0 to be sent, got %v (set: %t)", v, ok)
	}
	if record.HasWeight() || record.HasTag() {
		t.Fatalf("expected fields not applicable to MX to be omitted, got %+v", record)
	}
}

func TestExpandRecord_SRVFields(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceRecord().Schema, map[string]interface{}{
		"domain_id": 1,
		"host":      "_sip._tcp",
		"type":      "SRV",
		"data":      "sip.example.com",
		"priority":  10,
		"weight":    0,
		"port":      5060,
	})

	record := expandRecord(d)

	if record.GetPriority() != "10" || record.GetWeight() != "0" || record.GetPort() != "5060" {
		t.Fatalf("unexpected SRV fields: %+v", record)
	}
}

func TestFlattenRecordFields_MissingFieldsAreZero(t *testing.T) {
	record := domeneshop.DNSRecord{Type: "CAA"}
	record.SetFlags("128")

	fields := flattenRecordFields(record)

	if fields["flags"] != 128 {
		t.Fatalf("expected flags 128, got %d", fields["flags"])
	}
	if fields["tag"] != 0 {
		t.Fatalf("expected missing tag to be 0, got %d", fields["tag"])
	}
	if len(fields) != 10 {
		t.Fatalf("expected 10 fields, got %d", len(fields))
	}
}
