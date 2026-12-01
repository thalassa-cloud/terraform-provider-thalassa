package iam

import (
	"testing"

	tfschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func TestResourceServiceAccountAccessCredential(t *testing.T) {
	resource := ResourceServiceAccountAccessCredential()

	t.Run("resource schema validation", func(t *testing.T) {
		assert.NotNil(t, resource)
		schema := resource.Schema
		assert.True(t, schema["service_account_id"].Required)
		assert.True(t, schema["service_account_id"].ForceNew)
		assert.True(t, schema["scopes"].Optional)
		assert.True(t, schema["scopes"].ForceNew)
		assert.True(t, schema["expires_at"].Optional)
		assert.True(t, schema["expires_at"].ForceNew)
		assert.True(t, schema["id"].Computed)
		assert.True(t, schema["access_key"].Computed)
		assert.True(t, schema["access_key"].Sensitive)
		assert.True(t, schema["access_secret"].Computed)
		assert.True(t, schema["access_secret"].Sensitive)
	})

	t.Run("scopes accept unknown values", func(t *testing.T) {
		validateScope := resource.Schema["scopes"].Elem.(*tfschema.Schema).ValidateFunc
		assert.NotNil(t, validateScope)

		tests := []struct {
			name    string
			value   string
			wantErr bool
		}{
			{name: "known scope", value: "api:read"},
			{name: "unknown scope", value: "dns"},
			{name: "empty", value: "", wantErr: true},
			{name: "whitespace", value: "   ", wantErr: true},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, errs := validateScope(tt.value, "scopes")
				if tt.wantErr {
					assert.NotEmpty(t, errs)
					return
				}
				assert.Empty(t, errs)
			})
		}
	})

	t.Run("resource CRUD operations", func(t *testing.T) {
		assert.NotNil(t, resource.CreateContext)
		assert.NotNil(t, resource.ReadContext)
		assert.NotNil(t, resource.DeleteContext)
	})
}
