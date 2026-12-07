## 0.2.0 (Unreleased)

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
