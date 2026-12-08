package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func testAccCheckRecordDestroy(s *terraform.State) error {
	p, err := testAccProvider()
	if err != nil {
		return err
	}
	c := p.Meta().(*apiClient)
	auth := c.authContext(context.Background())

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "domeneshop_record" {
			continue
		}

		domainID, err := strconv.Atoi(rs.Primary.Attributes["domain_id"])
		if err != nil {
			return err
		}
		recordID, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return err
		}

		_, r, apiErr := c.client.DnsApi.GetRecord(auth, int32(domainID), int32(recordID)).Execute()
		if apiErr.Error() == "" {
			return fmt.Errorf("DNS record %d still exists", recordID)
		}
		if r == nil || r.StatusCode != 404 {
			return fmt.Errorf("error checking DNS record %d: %s", recordID, apiErr.Error())
		}
	}

	return nil
}

func testAccCheckForwardDestroy(s *terraform.State) error {
	p, err := testAccProvider()
	if err != nil {
		return err
	}
	c := p.Meta().(*apiClient)
	auth := c.authContext(context.Background())

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "domeneshop_forward" {
			continue
		}

		domainID, err := strconv.Atoi(rs.Primary.Attributes["domain_id"])
		if err != nil {
			return err
		}

		_, r, apiErr := c.client.ForwardsApi.GetForward(auth, int32(domainID), rs.Primary.ID).Execute()
		if apiErr.Error() == "" {
			return fmt.Errorf("HTTP forward %s still exists", rs.Primary.ID)
		}
		if r == nil || r.StatusCode != 404 {
			return fmt.Errorf("error checking HTTP forward %s: %s", rs.Primary.ID, apiErr.Error())
		}
	}

	return nil
}

// testAccImportStateIDWithDomain builds the "<domain_id>/<id>" import ID of a
// resource from its state.
func testAccImportStateIDWithDomain(name string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return "", fmt.Errorf("resource %s not found in state", name)
		}
		return fmt.Sprintf("%s/%s", rs.Primary.Attributes["domain_id"], rs.Primary.ID), nil
	}
}
