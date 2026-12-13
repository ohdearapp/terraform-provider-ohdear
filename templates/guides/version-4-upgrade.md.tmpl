---
page_title: "Upgrading to version 4"
subcategory: ""
description: |-
  What changes when you upgrade the provider from version 3 to version 4.
---

# Upgrading to version 4

Version 4 is built on HashiCorp's terraform-plugin-framework instead of the older plugin SDK. A few things change.

## Terraform 1.0 or later

Version 4 needs Terraform 1.0 or later, or any OpenTofu version.

## Provider settings must be known when you plan

`api_token`, `api_url` and `team_id` in the `provider` block cannot come from another resource any more. Version 3 accepted that. Version 4 stops with "Unknown Oh Dear provider setting". Use a variable, or the `OHDEAR_TOKEN`, `OHDEAR_API_URL` and `OHDEAR_TEAM_ID` environment variables.

## `ohdear_site` is removed

Use `ohdear_monitor`. It stores the same data, so you can move your state without touching the monitor in Oh Dear. Rename the resource type and add a `moved` block:

```hcl
resource "ohdear_monitor" "example" {
  url = "https://example.com"
}

moved {
  from = ohdear_site.example
  to   = ohdear_monitor.example
}
```

A `moved` block between two resource types needs Terraform 1.8 or later, or OpenTofu 1.10 or later. You can also remove the old resource from the state and import the monitor again. 1234 is the monitor ID, the number in the monitor's URL in Oh Dear.

```sh
terraform state rm ohdear_site.example
terraform import ohdear_monitor.example 1234
```

## Without a `checks` block, Terraform leaves checks alone

In version 3, a monitor without a `checks` block got a fixed set of checks. In version 4, Terraform does not manage checks when there is no `checks` block:

- A new monitor gets Oh Dear's default checks.
- An existing monitor keeps its checks as they are in Oh Dear.

On your first plan with version 4, Terraform shows the `checks` block being removed from these monitors. That only changes the state. Nothing changes in Oh Dear.

With a `checks` block, nothing changes. Each check in the block is off unless you set it to `true`.

## `performance` and `certificate_transparency` are removed

Remove them from your `checks` blocks. The performance check follows the uptime check. Oh Dear no longer has a certificate transparency check.

## `team_id = 0` is an error

Version 3 read `team_id = 0` as "use the team of the provider". In version 4, leave `team_id` out, or set it to `null`, for that. A `team_id` of 0 is now an error, so Terraform never plans to replace such a monitor.

## Changing `url` keeps the monitor

In version 3, a new `url` replaced the monitor, so its history in Oh Dear was lost. In version 4, Oh Dear updates the monitor in place.

## `certificate_health` and `mixed_content` need an https url

Setting either one to `true` on an `http://` url is now an error. In version 3, Oh Dear ignored it, so every plan showed a change.
