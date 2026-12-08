# Look up a domain by its exact name.
data "domeneshop_domain" "example" {
  domain = "example.com"
}

# Or by its ID.
data "domeneshop_domain" "by_id" {
  domain_id = 1234
}
