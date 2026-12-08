## 0.3.0 (December 8, 2026)

FEATURES:

- `data.domeneshop_domain`: look up a domain by its exact name with `domain`, as an alternative to `domain_id`. Unlike the substring filter of `data.domeneshop_domains`, it fails instead of guessing when no domain, or more than one, has that name.

ENHANCEMENTS:

- `domeneshop_record`: validate `type` (one of the upper-case record types the API supports) and `ttl` (a multiple of 60, at least 60) at plan time. A lower-case type previously caused a replacement on every apply.
- Upgrade terraform-plugin-sdk to v2.41.1 (Go 1.26), which removes 12 known vulnerabilities reachable through the old gRPC, x/net and x/text dependencies.
- Regenerate the documentation with terraform-plugin-docs v0.25.0.

## 0.2.0 (December 8, 2026)

BREAKING CHANGES:

- `data.domeneshop_records`: `domain_id` is now required.

BUG FIXES:

- Fix a crash when the API cannot be reached while reading a record or forward.
- `domeneshop_record`: zero values (e.g. MX priority `0`) are now sent to the API, and type-specific fields are refreshed so out-of-band changes are detected.
- `domeneshop_forward`: `frame` can be set back to `false`; the resource ID no longer depends on the `Location` response header.
- `data.domeneshop_records`: `tag` is now populated.
- API requests now honour Terraform cancellation and timeouts.

## 0.1.0 (January 11, 2021)

- Initial release
