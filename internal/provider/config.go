package provider

import (
	"github.com/ohdearapp/terraform-provider-ohdear/pkg/ohdear"
)

type Config struct {
	client *ohdear.Client
	teamID int
}
