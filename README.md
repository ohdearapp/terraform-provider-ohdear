# Terraform provider for Oh Dear

Manage your [Oh Dear](https://ohdear.app/) monitors with Terraform or OpenTofu.

Oh Dear maintains this provider. [Articulate](https://articulate.com/) built it and maintained it until 2026. Thank you to everybody at Articulate who worked on it.

## Usage

The provider needs an API token. Set it with `api_token` or the `OHDEAR_TOKEN` environment variable. You can create a token in Oh Dear under [API tokens](https://ohdear.app/user/api-tokens). The `team_id` is optional. You can also set it with `OHDEAR_TEAM_ID`.

<!-- x-release-please-start-version -->
```hcl
terraform {
  required_providers {
    ohdear = {
      source  = "ohdearapp/ohdear"
      version = "3.1.2"
    }
  }
}

provider "ohdear" {
  api_token = "my-api-token"
  team_id   = 1234 # optional
}
```
<!-- x-release-please-end -->

Add a monitor with an `ohdear_monitor` resource:

```hcl
resource "ohdear_monitor" "example" {
  url = "https://example.com"
}
```

Without a `checks` block, a new monitor gets the uptime and broken links checks, plus certificate health and mixed content for an https URL. Use the `checks` block to choose them. A check the block can set but does not is turned off. Checks the block cannot set, such as lighthouse, domain and cron, are left as they are in Oh Dear.

```hcl
resource "ohdear_monitor" "example" {
  url = "https://example.com"

  checks {
    uptime = true
  }
}
```

## Moving from articulate/ohdear

This is the same provider with a new name. The resources and their fields have not changed.

1. Change `source = "articulate/ohdear"` to `source = "ohdearapp/ohdear"`.
2. Point your state at the new name:

   ```sh
   terraform state replace-provider registry.terraform.io/articulate/ohdear registry.terraform.io/ohdearapp/ohdear
   terraform init -upgrade
   ```

   With OpenTofu, use `tofu` and `registry.opentofu.org` instead.

3. Run `terraform plan`. It should show no changes.

## Development

You need [Go](https://golang.org/doc/install), [golangci-lint](https://golangci-lint.run/) and [GoReleaser](https://goreleaser.com/).

```sh
make test     # unit tests
make lint
make generate # rebuild the docs in docs/
```

`make testacc` runs the acceptance tests. They run real Terraform against an in-memory fake of the Oh Dear API in `internal/fakeohdear`, so they need no API token and never create monitors on ohdear.app. When the provider starts using a new endpoint, add it to the fake first.

## Releases

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). [release-please](https://github.com/googleapis/release-please) reads them and opens a release pull request. Merging that pull request tags the release, and GoReleaser builds and signs it.

## License

MIT. See [LICENSE](LICENSE).
