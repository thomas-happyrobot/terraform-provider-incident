package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func TestAlertSourceTokenSensitive(t *testing.T) {
	var resp resource.SchemaResponse
	new(IncidentAlertSourceResource).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	token, ok := resp.Schema.Attributes["secret_token"].(schema.StringAttribute)
	if !ok || !token.Computed || !token.Sensitive {
		t.Fatal("secret_token must remain a computed sensitive string")
	}
}
