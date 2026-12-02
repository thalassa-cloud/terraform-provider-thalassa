package iaas

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	validate "github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	tcclient "github.com/thalassa-cloud/client-go/pkg/client"
	"github.com/thalassa-cloud/terraform-provider-thalassa/thalassa/convert"
	"github.com/thalassa-cloud/terraform-provider-thalassa/thalassa/provider"

	iaas "github.com/thalassa-cloud/client-go/iaas"
)

func resourceNatGateway() *schema.Resource {
	return &schema.Resource{
		Description:   "Create an NAT Gateway within a VPC",
		CreateContext: resourceNatGatewayCreate,
		ReadContext:   resourceNatGatewayRead,
		UpdateContext: resourceNatGatewayUpdate,
		DeleteContext: resourceNatGatewayDelete,
		Schema: map[string]*schema.Schema{
			"id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"organisation_id": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Reference to the Organisation of the NatGateway. If not provided, the organisation of the (Terraform) provider will be used.",
			},
			"vpc_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "VPC of the NatGateway",
			},
			"subnet_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Subnet of the NatGateway",
			},
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validate.StringLenBetween(1, 62),
				ForceNew:     true,
				Description:  "Name of the NatGateway",
			},
			"slug": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:         schema.TypeString,
				Default:      "",
				Optional:     true,
				ValidateFunc: validate.StringLenBetween(0, 255),
				Description:  "A human readable description about the natGateway",
			},
			"labels": {
				Type:        schema.TypeMap,
				Default:     make(map[string]string),
				Optional:    true,
				Description: "Labels for the NatGateway",
			},
			"annotations": {
				Type:        schema.TypeMap,
				Default:     make(map[string]string),
				Optional:    true,
				Description: "Annotations for the NatGateway",
			},
			"reserved_ip_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Reserved IP ID to attach to this NAT gateway. Set to empty string to detach.",
			},
			"endpoint_ip": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Endpoint IP of the NatGateway",
			},
			"endpoint_ipv6": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Endpoint IPv6 of the NatGateway",
			},
			"status": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Status of the NatGateway",
			},
			"v4_ip": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "V4 IP of the NatGateway",
			},
			"v6_ip": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "V6 IP of the NatGateway",
			},
			"security_group_attachments": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "List identities of security group that will be attached to the NAT Gateway",
				Elem: &schema.Schema{
					Type:        schema.TypeString,
					Description: "The identity of the security group that will be attached to the NAT Gateway",
				},
			},
			"instance_size": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Instance size of the NAT Gateway (for example ng-gp-small). Use the thalassa_natgateway_instance_size data source to look up available sizes.",
			},
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
			_, new := diff.GetChange("description")
			if new == nil {
				return diff.SetNew("description", "")
			}
			return nil
		},
	}
}

func resourceNatGatewayCreate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client, err := provider.GetClient(provider.GetProvider(m), d)
	if err != nil {
		return diag.FromErr(err)
	}

	securityGroupAttachments := convert.ConvertToStringSlice(d.Get("security_group_attachments"))

	createNatGateway := iaas.CreateVpcNatGateway{
		Name:                     d.Get("name").(string),
		Description:              d.Get("description").(string),
		Labels:                   convert.ConvertToMap(d.Get("labels")),
		Annotations:              convert.ConvertToMap(d.Get("annotations")),
		SubnetIdentity:           d.Get("subnet_id").(string),
		SecurityGroupAttachments: securityGroupAttachments,
	}
	if v, ok := d.GetOk("reserved_ip_id"); ok {
		reservedIPID := v.(string)
		createNatGateway.ReservedIpID = &reservedIPID
	}
	if v, ok := d.GetOk("instance_size"); ok {
		createNatGateway.InstanceSize = v.(string)
	}

	natGateway, err := client.IaaS().CreateNatGateway(ctx, createNatGateway)

	if err != nil {
		return diag.FromErr(err)
	}
	if natGateway != nil {
		d.SetId(natGateway.Identity)
		_ = d.Set("slug", natGateway.Slug)
		createdIdentity := natGateway.Identity

		// wait until the natGateway is ready and has an endpoint IP
		ctxWithTimeout, cancel := context.WithTimeout(ctx, 20*time.Minute)
		defer cancel()
		for {
			select {
			case <-ctxWithTimeout.Done():
				return diag.FromErr(fmt.Errorf("timeout while waiting for natGateway to be ready"))
			case <-time.After(1 * time.Second):
				// continue
				natGateway, err = client.IaaS().GetNatGateway(ctxWithTimeout, createdIdentity)
				if err != nil {
					if tcclient.IsNotFound(err) {
						return diag.FromErr(fmt.Errorf("natGateway %s was not found after creation", createdIdentity))
					}
					return diag.FromErr(err)
				}
				if natGateway == nil {
					return diag.FromErr(fmt.Errorf("natGateway %s was not found after creation", createdIdentity))
				}
				if strings.TrimSpace(natGateway.EndpointIP) != "" {
					_ = d.Set("status", natGateway.Status)
					_ = d.Set("endpoint_ip", natGateway.EndpointIP)
					_ = d.Set("endpoint_ipv6", natGateway.EndpointIPv6)
					_ = d.Set("v4_ip", natGateway.V4IP)
					_ = d.Set("v6_ip", natGateway.V6IP)
					return resourceNatGatewayRead(ctx, d, m)
				}
			}
		}
	}
	return resourceNatGatewayRead(ctx, d, m)
}

func resourceNatGatewayRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client, err := provider.GetClient(provider.GetProvider(m), d)
	if err != nil {
		return diag.FromErr(err)
	}

	id := d.Get("id").(string)
	natGateway, err := client.IaaS().GetNatGateway(ctx, id)
	if err != nil {
		if tcclient.IsNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(fmt.Errorf("error getting natGateway: %s", err))
	}
	if natGateway == nil {
		return diag.FromErr(fmt.Errorf("natGateway was not found"))
	}

	d.SetId(natGateway.Identity)
	_ = d.Set("name", natGateway.Name)
	_ = d.Set("slug", natGateway.Slug)
	_ = d.Set("description", natGateway.Description)
	_ = d.Set("labels", natGateway.Labels)
	_ = d.Set("annotations", natGateway.Annotations)
	_ = d.Set("subnet_id", natGateway.Subnet.Identity)
	_ = d.Set("vpc_id", natGateway.Vpc.Identity)
	_ = d.Set("endpoint_ip", natGateway.EndpointIP)
	_ = d.Set("endpoint_ipv6", natGateway.EndpointIPv6)
	_ = d.Set("status", natGateway.Status)
	_ = d.Set("v4_ip", natGateway.V4IP)
	_ = d.Set("v6_ip", natGateway.V6IP)
	_ = d.Set("reserved_ip_id", natGateway.ReservedIpID)
	_ = d.Set("instance_size", natGateway.InstanceSize)

	securityGroupAttachments := make([]string, len(natGateway.SecurityGroups))
	for i, securityGroup := range natGateway.SecurityGroups {
		securityGroupAttachments[i] = securityGroup.Identity
	}
	_ = d.Set("security_group_attachments", securityGroupAttachments)

	return nil
}

func resourceNatGatewayUpdate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client, err := provider.GetClient(provider.GetProvider(m), d)
	if err != nil {
		return diag.FromErr(err)
	}

	updateNatGateway := iaas.UpdateVpcNatGateway{
		Name:                     d.Get("name").(string),
		Description:              d.Get("description").(string),
		Labels:                   convert.ConvertToMap(d.Get("labels")),
		Annotations:              convert.ConvertToMap(d.Get("annotations")),
		SecurityGroupAttachments: convert.ConvertToStringSlice(d.Get("security_group_attachments")),
	}
	if d.HasChange("reserved_ip_id") {
		reservedIPID := d.Get("reserved_ip_id").(string)
		updateNatGateway.ReservedIpID = &reservedIPID
	}
	if d.HasChange("instance_size") {
		instanceSize := d.Get("instance_size").(string)
		updateNatGateway.InstanceSize = &instanceSize
	}

	natGateway, err := client.IaaS().UpdateNatGateway(ctx, d.Get("id").(string), updateNatGateway)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to update natGateway: %w", err))
	}
	if natGateway != nil {
		_ = d.Set("name", natGateway.Name)
		_ = d.Set("description", natGateway.Description)
		_ = d.Set("slug", natGateway.Slug)
		_ = d.Set("labels", natGateway.Labels)
		_ = d.Set("annotations", natGateway.Annotations)
		_ = d.Set("reserved_ip_id", natGateway.ReservedIpID)
		return nil
	}

	return resourceNatGatewayRead(ctx, d, m)
}

func resourceNatGatewayDelete(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client, err := provider.GetClient(provider.GetProvider(m), d)
	if err != nil {
		return diag.FromErr(err)
	}

	id := d.Get("id").(string)

	err = client.IaaS().DeleteNatGateway(ctx, id)
	if err != nil {
		if tcclient.IsNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	// wait until the natGateway is deleted
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	if err := client.IaaS().WaitUntilNatGatewayDeleted(ctxWithTimeout, id); err != nil {
		return diag.FromErr(fmt.Errorf("error waiting for natGateway to be deleted: %w", err))
	}
	d.SetId("")
	return nil
}
