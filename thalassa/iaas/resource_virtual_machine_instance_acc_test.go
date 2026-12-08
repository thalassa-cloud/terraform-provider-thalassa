package iaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccVirtualMachineInstance_machineTypeUpdate(t *testing.T) {
	vpcName := acctest.RandomWithPrefix("tf-acc-vpc")
	subnetName := acctest.RandomWithPrefix("tf-acc-subnet")
	instanceName := acctest.RandomWithPrefix("tf-acc-vmi")
	region := testAccRegion()
	availabilityZone := testAccAvailabilityZone()
	volumeType := testAccVolumeType()
	machineImage := testAccMachineImage()

	var instanceID string

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualMachineInstanceConfig(vpcName, subnetName, instanceName, region, availabilityZone, volumeType, machineImage, "dgp-medium"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("thalassa_virtual_machine_instance.test", "name", instanceName),
					resource.TestCheckResourceAttr("thalassa_virtual_machine_instance.test", "machine_type", "dgp-medium"),
					resource.TestCheckResourceAttr("thalassa_virtual_machine_instance.test", "machine_image", machineImage),
					resource.TestCheckResourceAttr("thalassa_virtual_machine_instance.test", "availability_zone", availabilityZone),
					resource.TestCheckResourceAttrPair("thalassa_virtual_machine_instance.test", "subnet_id", "thalassa_subnet.test", "id"),
					resource.TestCheckResourceAttrSet("thalassa_virtual_machine_instance.test", "id"),
					resource.TestCheckResourceAttrSet("thalassa_virtual_machine_instance.test", "status"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources["thalassa_virtual_machine_instance.test"]
						if !ok {
							return fmt.Errorf("resource thalassa_virtual_machine_instance.test not found")
						}
						instanceID = rs.Primary.ID
						return nil
					},
				),
			},
			{
				Config: testAccVirtualMachineInstanceConfig(vpcName, subnetName, instanceName, region, availabilityZone, volumeType, machineImage, "dgp-large"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceIDUnchanged("thalassa_virtual_machine_instance.test", &instanceID),
					resource.TestCheckResourceAttr("thalassa_virtual_machine_instance.test", "name", instanceName),
					resource.TestCheckResourceAttr("thalassa_virtual_machine_instance.test", "machine_type", "dgp-large"),
					resource.TestCheckResourceAttrPair("thalassa_virtual_machine_instance.test", "subnet_id", "thalassa_subnet.test", "id"),
					resource.TestCheckResourceAttrSet("thalassa_virtual_machine_instance.test", "status"),
				),
			},
		},
	})
}

func testAccVirtualMachineInstanceConfig(vpcName, subnetName, instanceName, region, availabilityZone, volumeType, machineImage, machineType string) string {
	return fmt.Sprintf(`
%s

%s

resource "thalassa_virtual_machine_instance" "test" {
  name                = %q
  subnet_id           = thalassa_subnet.test.id
  machine_type        = %q
  machine_image       = %q
  availability_zone   = %q
  root_volume_size_gb = 20
  root_volume_type    = %q
}
`, testAccProviderBlock(), testAccVpcSubnetConfigBlock(vpcName, subnetName, region), instanceName, machineType, machineImage, availabilityZone, volumeType)
}
