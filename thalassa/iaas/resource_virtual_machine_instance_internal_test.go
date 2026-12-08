package iaas

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"

	iaasclient "github.com/thalassa-cloud/client-go/iaas"
)

func TestMachineTypeSchemaAllowsInPlaceUpdate(t *testing.T) {
	t.Parallel()

	resource := resourceVirtualMachineInstance()
	if !assert.NotNil(t, resource) {
		return
	}

	machineType, ok := resource.Schema["machine_type"]
	if !assert.True(t, ok) {
		return
	}
	assert.False(t, machineType.ForceNew)
}

func TestMachineTypeMatchesRef(t *testing.T) {
	t.Parallel()

	machineType := &iaasclient.MachineType{
		Identity: "mt-1",
		Name:     "t4.small",
		Slug:     "t4-small",
	}

	tests := []struct {
		name string
		mt   *iaasclient.MachineType
		ref  string
		want bool
	}{
		{name: "nil machine type", mt: nil, ref: "mt-1", want: false},
		{name: "empty ref", mt: machineType, ref: " ", want: false},
		{name: "identity", mt: machineType, ref: "MT-1", want: true},
		{name: "name", mt: machineType, ref: "T4.SMALL", want: true},
		{name: "slug", mt: machineType, ref: "t4-small", want: true},
		{name: "different", mt: machineType, ref: "mt-other", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, machineTypeMatchesRef(tt.mt, tt.ref))
		})
	}
}

func TestMachineUpdateStatusSettled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status string
		want   bool
	}{
		{status: "ready", want: true},
		{status: "Running", want: true},
		{status: "stopped", want: true},
		{status: "updating", want: false},
		{status: "failed", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, machineUpdateStatusSettled(tt.status))
		})
	}
}

func TestMachineUpdateFailedStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		machine *iaasclient.Machine
		wantErr string
	}{
		{name: "nil", machine: nil},
		{name: "running", machine: &iaasclient.Machine{Status: iaasclient.ResourceStatus{Status: "running"}}},
		{
			name: "failed with message",
			machine: &iaasclient.Machine{Status: iaasclient.ResourceStatus{
				Status:        "failed",
				StatusMessage: "capacity",
			}},
			wantErr: "virtual machine instance update failed: failed (capacity)",
		},
		{
			name:    "error without message",
			machine: &iaasclient.Machine{Status: iaasclient.ResourceStatus{Status: "error"}},
			wantErr: "virtual machine instance update failed with status: error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := machineUpdateFailedStatus(tt.machine)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			if assert.Error(t, err) {
				assert.Equal(t, tt.wantErr, err.Error())
			}
		})
	}
}

func TestSetMachineTypeField(t *testing.T) {
	t.Parallel()

	machineType := &iaasclient.MachineType{
		Identity: "mt-identity",
		Slug:     "mt-slug",
		Name:     "MT Name",
	}

	tests := []struct {
		name        string
		current     string
		expected    string
		description string
	}{
		{
			name:        "empty state uses slug when available",
			current:     "",
			expected:    "mt-slug",
			description: "uses API slug when state is empty",
		},
		{
			name:        "matching identity preserved",
			current:     "mt-identity",
			expected:    "mt-identity",
			description: "keeps identity reference when unchanged",
		},
		{
			name:        "matching slug preserved",
			current:     "mt-slug",
			expected:    "mt-slug",
			description: "keeps slug reference when unchanged",
		},
		{
			name:        "matching name preserved case-insensitively",
			current:     "mt name",
			expected:    "mt name",
			description: "keeps name reference when unchanged",
		},
		{
			name:        "drift detected from out-of-band change",
			current:     "old-machine-type",
			expected:    "mt-identity",
			description: "uses API identity when state no longer matches",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{
				"machine_type": {Type: schema.TypeString, Optional: true},
			}, map[string]any{
				"machine_type": tt.current,
			})

			setMachineTypeField(d, machineType)
			assert.Equal(t, tt.expected, d.Get("machine_type"), tt.description)
		})
	}
}
