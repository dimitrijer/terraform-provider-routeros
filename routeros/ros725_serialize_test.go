package routeros

import (
	"fmt"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// Offline regression tests for the request bodies this fork sends to
// RouterOS 7.25. They exercise the serializer only; no router is contacted.

func withRouterOSVersion(t *testing.T, v string) {
	t.Helper()
	prev := RouterOSVersion
	RouterOSVersion = v
	t.Cleanup(func() { RouterOSVersion = prev })
}

// plannedData builds ResourceData the way a create plan would: every configured
// attribute in the diff, with the raw config attached (the serializer consults
// it to tell configured attributes from computed ones). The diff is built by
// hand because schema.Resource.Diff runs diff-suppressors that need a raw
// config only a real plan provides.
func plannedData(t *testing.T, r *schema.Resource, cfg map[string]interface{}) *schema.ResourceData {
	t.Helper()
	typ := r.CoreConfigSchema().ImpliedType()
	attrs := map[string]cty.Value{}
	for name, at := range typ.AttributeTypes() {
		attrs[name] = cty.NullVal(at)
	}
	diffAttrs := map[string]*terraform.ResourceAttrDiff{}
	for k, v := range cfg {
		switch x := v.(type) {
		case string:
			attrs[k] = cty.StringVal(x)
		case int:
			attrs[k] = cty.NumberIntVal(int64(x))
		case bool:
			attrs[k] = cty.BoolVal(x)
		default:
			t.Fatalf("plannedData: unsupported value type for %s: %T", k, v)
		}
		diffAttrs[k] = &terraform.ResourceAttrDiff{New: fmt.Sprint(v)}
	}
	d, err := schema.InternalMap(r.Schema).Data(nil, &terraform.InstanceDiff{
		Attributes: diffAttrs,
		RawConfig:  cty.ObjectVal(attrs),
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestROS725_IpServiceSendsAvailableFrom(t *testing.T) {
	withRouterOSVersion(t, "7.25.3")
	r := ResourceIpService()
	d := plannedData(t, r, map[string]interface{}{
		"numbers": "ssh",
		"port":    22,
		"address": "10.0.0.0/8,192.168.0.0/16",
	})

	item, _ := TerraformResourceDataToMikrotik(r.Schema, d)
	if got := item["available-from"]; got != "10.0.0.0/8,192.168.0.0/16" {
		t.Fatalf("available-from = %q, want the configured address list (item: %v)", got, item)
	}
	if _, ok := item["address"]; ok {
		t.Fatalf("legacy 'address' must not be sent on 7.25 (item: %v)", item)
	}
}

func TestROS725_IpServiceReadsAvailableFrom(t *testing.T) {
	withRouterOSVersion(t, "7.25.3")
	r := ResourceIpService()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"numbers": "ssh"})

	diags := MikrotikResourceDataToTerraform(MikrotikItem{
		".id": "*3", "name": "ssh", "port": "22", "disabled": "false",
		"available-from": "10.0.0.0/8",
	}, r.Schema, d)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if got := d.Get("address").(string); got != "10.0.0.0/8" {
		t.Fatalf("address = %q, want value read from available-from", got)
	}
}

func TestROS725_BgpDoesNotSendAddPathOut(t *testing.T) {
	withRouterOSVersion(t, "7.25.3")
	for name, r := range map[string]*schema.Resource{
		"connection": ResourceRoutingBgpConnection(),
		"template":   ResourceRoutingBgpTemplate(),
	} {
		if _, ok := r.Schema["add_path_out"]; ok {
			t.Fatalf("%s: add_path_out must not be in the schema", name)
		}
		d := plannedData(t, r, map[string]interface{}{"name": "x", "as": "65000"})
		item, _ := TerraformResourceDataToMikrotik(r.Schema, d)
		if _, ok := item["add-path-out"]; ok {
			t.Fatalf("%s: add-path-out must not be sent (item: %v)", name, item)
		}
	}
}

// Upstream #944: updating an existing address (e.g. its comment) re-sent the
// vrf read back into state, and RouterOS 7.21+ rejects that.
func TestROS725_IpAddressUpdateDoesNotSendVrf(t *testing.T) {
	withRouterOSVersion(t, "7.25.3")
	r := ResourceIPAddress()
	typ := r.CoreConfigSchema().ImpliedType()
	attrs := map[string]cty.Value{}
	for name, at := range typ.AttributeTypes() {
		attrs[name] = cty.NullVal(at)
	}
	attrs["address"] = cty.StringVal("10.255.0.1/32")
	attrs["interface"] = cty.StringVal("lo")
	attrs["comment"] = cty.StringVal("loopback")
	cfg := cty.ObjectVal(attrs)

	d, err := schema.InternalMap(r.Schema).Data(
		&terraform.InstanceState{ID: "*1", Attributes: map[string]string{
			"id": "*1", "address": "10.255.0.1/32", "interface": "lo", "vrf": "main", "network": "10.255.0.1",
		}},
		&terraform.InstanceDiff{
			Attributes: map[string]*terraform.ResourceAttrDiff{"comment": {Old: "", New: "loopback"}},
			RawConfig:  cfg,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	item, _ := TerraformResourceDataToMikrotik(r.Schema, d)
	if _, ok := item["vrf"]; ok {
		t.Fatalf("vrf must not be sent on /ip/address update (item: %v)", item)
	}
	if item["comment"] != "loopback" {
		t.Fatalf("comment change missing from update (item: %v)", item)
	}
}

// New 7.22+ settings must not be sent unless configured, so adding them to the
// schema can never change a device that does not set them.
func TestROS725_NewFieldsNotSentWhenUnset(t *testing.T) {
	withRouterOSVersion(t, "7.25.3")
	cases := []struct {
		r      *schema.Resource
		config map[string]interface{}
		fields []string
	}{
		{ResourceInterfaceBridge(), map[string]interface{}{"name": "br"},
			[]string{"dhcpv6-snooping", "ra-guard", "managed", "mlag-init-delay", "mlag-lacp-fallback",
				"mlag-heartbeat", "mlag-peer-port", "mlag-priority"}},
		{ResourceInterfaceBridgePort(), map[string]interface{}{"bridge": "br", "interface": "ether1"},
			[]string{"trusted-arp", "trusted-dhcpv6", "trusted-ra", "managed", "actual-path-cost"}},
		{ResourceInterfaceVlan(), map[string]interface{}{"name": "v", "interface": "br", "vlan_id": 10},
			[]string{"arp-accept", "l3-hw-offloading", "hw-offloaded"}},
		{ResourceInterfaceVxlan(), map[string]interface{}{"name": "vx", "vni": 199},
			[]string{"arp-accept"}},
		{ResourceDhcpServerNetwork(), map[string]interface{}{"address": "192.168.88.0/24"},
			[]string{"netmask"}},
		{ResourceDhcpServer(), map[string]interface{}{"name": "d", "interface": "br"},
			[]string{"add-dns-entries-suffix"}},
	}
	for _, c := range cases {
		d := plannedData(t, c.r, c.config)
		item, md := TerraformResourceDataToMikrotik(c.r.Schema, d)
		for _, f := range c.fields {
			if v, ok := item[f]; ok {
				t.Errorf("%s: %s sent while unset (value %q)", md.Path, f, v)
			}
		}
	}
}

func TestROS725_RomonIdTransform(t *testing.T) {
	withRouterOSVersion(t, "7.25.3")
	r := ResourceToolRomon()

	// Write: romon_id is sent as RouterOS `id`; unset secrets are never sent.
	d := plannedData(t, r, map[string]interface{}{"enabled": true, "romon_id": "00:00:00:00:00:00"})
	item, md := TerraformResourceDataToMikrotik(r.Schema, d)
	if md.Path != "/tool/romon" {
		t.Fatalf("path = %q", md.Path)
	}
	if item["id"] != "00:00:00:00:00:00" || item["enabled"] != "yes" {
		t.Fatalf("unexpected request body: %v", item)
	}
	for _, f := range []string{"romon-id", "secrets", "current-id"} {
		if _, ok := item[f]; ok {
			t.Fatalf("%s must not be sent (item: %v)", f, item)
		}
	}

	// Read: RouterOS `id` lands in romon_id.
	d = plannedData(t, r, map[string]interface{}{})
	if diags := MikrotikResourceDataToTerraform(MikrotikItem{
		"enabled": "true", "id": "00:00:00:00:00:00", "current-id": "4C:5E:0C:EF:FA:B1", "secrets": "",
	}, r.Schema, d); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if d.Get("romon_id") != "00:00:00:00:00:00" || d.Get("current_id") != "4C:5E:0C:EF:FA:B1" || d.Get("enabled") != true {
		t.Fatalf("read mismatch: romon_id=%v current_id=%v enabled=%v", d.Get("romon_id"), d.Get("current_id"), d.Get("enabled"))
	}
}

// routeros_ip_proxy attributes are Optional+Computed: only configured ones are sent.
func TestROS725_ProxySendsOnlyConfigured(t *testing.T) {
	withRouterOSVersion(t, "7.25.3")
	r := ResourceIpProxy()
	d := plannedData(t, r, map[string]interface{}{"enabled": true, "src_address": "192.168.87.3"})
	item, md := TerraformResourceDataToMikrotik(r.Schema, d)
	if md.Path != "/ip/proxy" || item["enabled"] != "yes" || item["src-address"] != "192.168.87.3" {
		t.Fatalf("unexpected request: %s %v", md.Path, item)
	}
	if len(item) != 2 {
		t.Fatalf("only configured attributes may be sent, got %v", item)
	}
}
