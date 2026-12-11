---
page_title: "Moving from articulate/ohdear"
subcategory: ""
description: |-
  Move your state from articulate/ohdear to ohdearapp/ohdear.
---

# Moving from articulate/ohdear

Articulate built this provider and published it as `articulate/ohdear`. Oh Dear maintains it now, as `ohdearapp/ohdear`. The resources and their fields have not changed, so moving over takes two steps.

## 1. Change the source

```hcl
terraform {
  required_providers {
    ohdear = {
      source = "ohdearapp/ohdear"
    }
  }
}
```

## 2. Point your state at the new name

```sh
terraform state replace-provider registry.terraform.io/articulate/ohdear registry.terraform.io/ohdearapp/ohdear
terraform init -upgrade
```

With OpenTofu:

```sh
tofu state replace-provider registry.opentofu.org/articulate/ohdear registry.opentofu.org/ohdearapp/ohdear
tofu init -upgrade
```

Then run `terraform plan` or `tofu plan`. It should show no changes.
