package provider

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// providerFactories are used to instantiate a provider during acceptance testing.
// The factory function will be invoked for every Terraform CLI command executed
// to create a provider server to which the CLI can reattach.
var providerFactories = map[string]func() (*schema.Provider, error){
	"domeneshop": func() (*schema.Provider, error) {
		return New("dev")(), nil
	},
}

func TestProvider(t *testing.T) {
	if err := New("dev")().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func testAccPreCheck(t *testing.T) {
	if v := os.Getenv("DOMENESHOP_TOKEN"); v == "" {
		t.Fatal("DOMENESHOP_TOKEN must be set for acceptance tests")
	}
	if v := os.Getenv("DOMENESHOP_SECRET"); v == "" {
		t.Fatal("DOMENESHOP_SECRET must be set for acceptance tests")
	}
	if v := os.Getenv("DOMENESHOP_DOMAIN"); v == "" {
		t.Fatal("DOMENESHOP_DOMAIN must be set for acceptance tests")
	}
}

var (
	testAccProviderOnce     sync.Once
	testAccProviderInstance *schema.Provider
)

// testAccProvider returns a provider configured from the environment, for
// checks that call the API outside of a Terraform run (e.g. CheckDestroy).
func testAccProvider() *schema.Provider {
	testAccProviderOnce.Do(func() {
		p := New("dev")()
		if diags := p.Configure(context.Background(), terraform.NewResourceConfigRaw(nil)); diags.HasError() {
			panic(diags[0].Summary)
		}
		testAccProviderInstance = p
	})
	return testAccProviderInstance
}
