package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var (
	testAccProvider          *schema.Provider
	testAccProviderFactories = map[string]func() (*schema.Provider, error){}
)

func init() {
	testAccProvider = New()
	testAccProviderFactories = map[string]func() (*schema.Provider, error){
		"ohdear": func() (*schema.Provider, error) {
			return New(), nil
		},
	}
}

func TestProvider(t *testing.T) {
	provider := New()
	if err := provider.InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func TestProvider_impl(_ *testing.T) {
	var _ schema.Provider = *New() //nolint:staticcheck
}

func testAccPreCheck(t *testing.T) {
	t.Helper()

	diags := testAccProvider.Configure(t.Context(), terraform.NewResourceConfigRaw(nil))
	if diags.HasError() {
		t.Fatal(diags[0].Summary)
	}
}
