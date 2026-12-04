package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/api"
	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/client"
)

const packageName = "pfSense-pkg-haproxy"

func setup(ctx context.Context, c *client.NexusClient, base string, wait func(context.Context) error) error {
	global, err := request[api.HaproxyGlobal](ctx, c, base, "/ports/haproxy/global", http.MethodGet, nil)
	if err != nil {
		return err
	}
	resolvers, err := request[api.HaproxyResolverList](ctx, c, base, "/ports/haproxy/resolvers", http.MethodGet, nil)
	if err != nil {
		return err
	}
	if (global.Enable != nil && *global.Enable) || (resolvers.Resolvers != nil && len(*resolvers.Resolvers) != 0) {
		return fmt.Errorf("acceptance setup refuses existing HAProxy configuration")
	}
	if err := configureUPnP(ctx, c, base); err != nil {
		return err
	}
	if err := installHAProxy(ctx, c, base, wait); err != nil {
		return err
	}
	return configureHAProxy(ctx, c, base, global)
}

func configureUPnP(ctx context.Context, c *client.NexusClient, base string) error {
	config := api.UPnPConfig{
		Enable: new(false), EnableUpnp: new(false), EnableNatpmp: new(false),
		ExtIface: new("wan"), IfaceArray: &[]string{"wan"},
	}
	result, err := request[api.Result](ctx, c, base, "/services/upnp", http.MethodPost,
		api.ServicesUPnPConfigReq{Config: &config})
	if err != nil {
		return err
	}
	if result.Result == nil || *result.Result == "" {
		return fmt.Errorf("UPnP configuration did not confirm success")
	}
	read, err := request[api.ServicesUPnPConfig](ctx, c, base, "/services/upnp", http.MethodGet, nil)
	if err != nil {
		return err
	}
	if read.Config == nil || read.Config.Enable == nil || *read.Config.Enable ||
		read.Config.EnableUpnp == nil || *read.Config.EnableUpnp ||
		read.Config.EnableNatpmp == nil || *read.Config.EnableNatpmp ||
		read.Config.IfaceArray == nil || len(*read.Config.IfaceArray) != 1 ||
		!strings.EqualFold((*read.Config.IfaceArray)[0], "wan") ||
		read.Config.ExtIface == nil || !strings.EqualFold(*read.Config.ExtIface, "wan") {
		return fmt.Errorf("UPnP must remain disabled with explicit WAN interfaces")
	}
	return nil
}

func installed(ctx context.Context, c *client.NexusClient, base string) (bool, error) {
	list, err := request[api.Packages](ctx, c, base, "/system/package/installed", http.MethodGet, nil)
	if err != nil {
		return false, err
	}
	if list.Packages == nil {
		return false, fmt.Errorf("installed package list is missing")
	}
	for _, item := range *list.Packages {
		if item.Name != nil && *item.Name == packageName {
			return true, nil
		}
	}
	return false, nil
}

func installHAProxy(ctx context.Context, c *client.NexusClient, base string, wait func(context.Context) error) error {
	found, err := installed(ctx, c, base)
	if err != nil || found {
		return err
	}
	progress, err := request[api.InstallPackagesResponse](ctx, c, base, "/system/package/install", http.MethodPost,
		api.InstallPackagesOpt{Packages: &[]api.InstallPackageOpt{{Name: new(packageName)}}})
	if err != nil {
		return err
	}
	for {
		if err := checkProgress(progress); err != nil {
			return err
		}
		found, err = installed(ctx, c, base)
		if err != nil || found {
			return err
		}
		if err := wait(ctx); err != nil {
			return fmt.Errorf("wait for HAProxy installation: %w", err)
		}
		progress, err = request[api.InstallPackagesResponse](ctx, c, base,
			"/system/package/progress", http.MethodGet, nil)
		if err != nil {
			return err
		}
	}
}

func checkProgress(progress api.InstallPackagesResponse) error {
	if progress.Progress == nil || progress.Transaction == nil || *progress.Transaction == "" {
		return fmt.Errorf("HAProxy installation progress is missing")
	}
	for _, item := range *progress.Progress {
		if item.Error != nil && *item.Error != "" {
			return fmt.Errorf("HAProxy package installation failed")
		}
	}
	return nil
}

func configureHAProxy(ctx context.Context, c *client.NexusClient, base string, global api.HaproxyGlobal) error {
	global.Enable, global.Localstatsport = new(true), new("2200")
	saved, err := request[api.HaproxyGlobal](ctx, c, base, "/ports/haproxy/global", http.MethodPost, global)
	if err != nil {
		return err
	}
	if saved.Enable == nil || !*saved.Enable {
		return fmt.Errorf("HAProxy enablement was not confirmed")
	}
	resolver, err := request[api.HaproxyResolver](ctx, c, base, "/ports/haproxy/resolvers", http.MethodPost,
		api.HaproxyResolver{Name: new("acceptance"), Server: new("localhost"), Port: new("53")})
	if err != nil {
		return err
	}
	if resolver.Id == nil || *resolver.Id == "" {
		return fmt.Errorf("HAProxy resolver creation returned no identifier")
	}
	list, err := request[api.HaproxyResolverList](ctx, c, base, "/ports/haproxy/resolvers", http.MethodGet, nil)
	if err != nil {
		return err
	}
	if list.Resolvers == nil || len(*list.Resolvers) != 1 || (*list.Resolvers)[0].Id == nil ||
		*(*list.Resolvers)[0].Id != *resolver.Id {
		return fmt.Errorf("HAProxy resolver was not retained")
	}
	return applyHAProxy(ctx, c, base)
}

func applyHAProxy(ctx context.Context, c *client.NexusClient, base string) error {
	result, err := request[api.HaproxyApplyResult](ctx, c, base, "/ports/haproxy/apply", http.MethodPost, nil)
	if err != nil {
		return err
	}
	if (result.Errors != nil && *result.Errors != "") || result.Result == nil {
		return fmt.Errorf("HAProxy configuration could not be applied")
	}
	stats, err := request[api.HaproxyResolverStatsResult](ctx, c, base,
		"/ports/haproxy/resolverstats", http.MethodGet, nil)
	if err != nil {
		return err
	}
	if stats.Lines == nil || len(*stats.Lines) == 0 {
		return fmt.Errorf("HAProxy resolver statistics are missing")
	}
	for _, line := range *stats.Lines {
		if strings.Contains(line, "nameserver acceptance:") {
			return nil
		}
	}
	return fmt.Errorf("HAProxy statistics omit the acceptance resolver")
}
