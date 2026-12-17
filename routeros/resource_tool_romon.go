package routeros

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

/*
{
  "current-id": "4C:5E:0C:EF:FA:B1",
  "enabled": "true",
  "id": "00:00:00:00:00:00",
  "secrets": ""
}
*/

// ResourceToolRomon https://help.mikrotik.com/docs/spaces/ROS/pages/8978569/RoMON
func ResourceToolRomon() *schema.Resource {
	resSchema := map[string]*schema.Schema{
		MetaResourcePath: PropResourcePath("/tool/romon"),
		MetaId:           PropId(Id),
		// RouterOS calls the RoMON identifier `id`, which Terraform reserves.
		MetaTransformSet: PropTransformSet("romon_id: id"),

		"current_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The RoMON ID in use (the MAC of the first interface when romon_id is 00:00:00:00:00:00).",
		},
		"enabled": {
			Type:        schema.TypeBool,
			Optional:    true,
			Computed:    true,
			Description: "Whether RoMON is enabled.",
		},
		"romon_id": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
			Description: "RoMON ID (MAC address format). 00:00:00:00:00:00 uses the MAC address of the first " +
				"interface, see current_id.",
		},
		"secrets": {
			Type:      schema.TypeString,
			Optional:  true,
			Computed:  true,
			Sensitive: true,
			Description: "Comma-separated list of RoMON secrets. Left unset, the device value is kept and never " +
				"written by this resource.",
		},
	}

	return &schema.Resource{
		CreateContext: DefaultSystemCreate(resSchema),
		ReadContext:   DefaultSystemRead(resSchema),
		UpdateContext: DefaultSystemUpdate(resSchema),
		DeleteContext: DefaultSystemDelete(resSchema),

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: resSchema,
	}
}
