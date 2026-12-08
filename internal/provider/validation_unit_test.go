package provider

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/innovationnorway/go-domeneshop/api/v0/domeneshop"
)

func TestFindDomainByName(t *testing.T) {
	domains := []domeneshop.Domain{
		testDomain(1, "minsikri.no"),
		testDomain(2, "sikri.no"),
		testDomain(3, "sikri.no.example"),
	}

	for _, name := range []string{"sikri.no", "SIKRI.NO", "sikri.no.", " sikri.no "} {
		got, err := findDomainByName(domains, name)
		if err != nil {
			t.Fatalf("%q: unexpected error: %s", name, err)
		}
		if got.GetId() != 2 {
			t.Fatalf("%q: expected domain 2, got %d (%s)", name, got.GetId(), got.GetDomain())
		}
	}

	if _, err := findDomainByName(domains, "sikri"); err == nil {
		t.Fatal("expected an error for a name that only matches as a substring")
	}

	dup := append(domains, testDomain(4, "Sikri.no"))
	if _, err := findDomainByName(dup, "sikri.no"); err == nil {
		t.Fatal("expected an error for an ambiguous name")
	}
}

func testDomain(id int32, name string) domeneshop.Domain {
	var d domeneshop.Domain
	d.SetId(id)
	d.SetDomain(name)
	return d
}

func TestTTLValidation(t *testing.T) {
	validate := resourceRecord().Schema["ttl"].ValidateDiagFunc

	for _, ttl := range []int{60, 300, 3600, 86400} {
		if diags := validate(ttl, cty.Path{}); diags.HasError() {
			t.Errorf("ttl %d: unexpected errors: %v", ttl, diags)
		}
	}
	for _, ttl := range []int{0, -60, 30, 90, 301} {
		if diags := validate(ttl, cty.Path{}); !diags.HasError() {
			t.Errorf("ttl %d: expected an error", ttl)
		}
	}
}

func TestRecordTypeValidation(t *testing.T) {
	validate := resourceRecord().Schema["type"].ValidateDiagFunc

	for _, v := range recordTypes {
		if diags := validate(v, cty.Path{}); diags.HasError() {
			t.Errorf("type %q: unexpected error: %v", v, diags)
		}
	}
	for _, v := range []string{"cname", "Mx", "SOA", ""} {
		if diags := validate(v, cty.Path{}); !diags.HasError() {
			t.Errorf("type %q: expected an error", v)
		}
	}
}
