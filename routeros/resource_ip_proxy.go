package routeros

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

/*
{
  "always-from-cache": "false",
  "anonymous": "false",
  "cache-administrator": "webmaster",
  "cache-hit-dscp": "4",
  "cache-on-disk": "false",
  "cache-path": "web-proxy",
  "enabled": "true",
  "max-cache-object-size": "2048KiB",
  "max-cache-size": "none",
  "max-client-connections": "600",
  "max-fresh-time": "3d",
  "max-server-connections": "600",
  "parent-proxy": "::",
  "parent-proxy-port": "0",
  "port": "8080",
  "serialize-connections": "false",
  "src-address": "192.168.87.3"
}
*/

// ResourceIpProxy https://help.mikrotik.com/docs/spaces/ROS/pages/132350014/Web+Proxy
//
// Every attribute is Optional+Computed without a default: attributes left out of
// the configuration keep the device value.
func ResourceIpProxy() *schema.Resource {
	optBool := func(desc string) *schema.Schema {
		return &schema.Schema{Type: schema.TypeBool, Optional: true, Computed: true, Description: desc}
	}
	optInt := func(desc string) *schema.Schema {
		return &schema.Schema{Type: schema.TypeInt, Optional: true, Computed: true, Description: desc}
	}
	optStr := func(desc string) *schema.Schema {
		return &schema.Schema{Type: schema.TypeString, Optional: true, Computed: true, Description: desc}
	}

	resSchema := map[string]*schema.Schema{
		MetaResourcePath: PropResourcePath("/ip/proxy"),
		MetaId:           PropId(Id),

		"always_from_cache":      optBool("Ignore client refresh requests if the content is considered fresh."),
		"anonymous":              optBool("If enabled, do not pass the client IP address to remote servers."),
		"cache_administrator":    optStr("Administrator e-mail shown on proxy error pages."),
		"cache_hit_dscp":         optInt("DSCP value set on packets served from the cache."),
		"cache_on_disk":          optBool("Whether to store the cache on disk."),
		"cache_path":             optStr("Path of the on-disk cache."),
		"enabled":                optBool("Whether the web proxy is enabled."),
		"max_cache_object_size":  optStr("Maximum size of a cached object."),
		"max_cache_size":         optStr("Maximum cache size (`none`, `unlimited` or a size)."),
		"max_client_connections": optInt("Maximum number of client connections."),
		"max_fresh_time":         optStr("Maximum time an object is considered fresh."),
		"max_server_connections": optInt("Maximum number of connections to servers."),
		"parent_proxy":           optStr("Parent proxy address."),
		"parent_proxy_port":      optInt("Parent proxy port."),
		"port":                   optInt("Listening port(s)."),
		"serialize_connections":  optBool("Do not open more than one connection per server for client requests."),
		"src_address":            optStr("Source address used for connections to servers."),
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
