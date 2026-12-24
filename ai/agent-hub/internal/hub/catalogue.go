package hub

import (
	"cmp"
	"fmt"
	"sync"
)

type loadError struct {
	Message string `json:"message"`
}

func (e loadError) text() string { return cmp.Or(e.Message, "unknown error") }

type installedPlugins struct {
	Marketplaces []struct {
		Name    string `json:"name"`
		Plugins []struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			Installed    bool   `json:"installed"`
			Enabled      *bool  `json:"enabled"`
			Version      string `json:"version"`
			LocalVersion string `json:"localVersion"`
			Path         string `json:"path"`
			Source       struct {
				Type string `json:"type"`
			} `json:"source"`
		} `json:"plugins"`
	} `json:"marketplaces"`
	Errors []loadError `json:"marketplaceLoadErrors"`
}

type listedSkills struct {
	Data []struct {
		Errors []loadError `json:"errors"`
		Skills []struct {
			Name          string `json:"name"`
			Path          string `json:"path"`
			Enabled       *bool  `json:"enabled"`
			PluginID      string `json:"pluginId"`
			PluginEnabled *bool  `json:"pluginEnabled"`
		} `json:"skills"`
	} `json:"data"`
}

func isOn(flag *bool) bool { return flag == nil || *flag }

// Catalogue lists plugins, and skills when asked: that starts every remote plugin.
func (c *CodexClient) Catalogue(includeSkills bool) (Catalogue, error) {
	var catalogue Catalogue
	config, err := c.readConfig()
	if err != nil {
		return catalogue, err
	}
	overrides := config.Object("plugins")
	var installed installedPlugins
	if err := c.call("plugin/installed", map[string]any{"cwds": []string{c.Home}}, &installed); err != nil {
		return catalogue, err
	}
	for _, marketplace := range installed.Marketplaces {
		for _, p := range marketplace.Plugins {
			if !p.Installed {
				continue
			}
			plugin := NativePlugin{
				ID:          cmp.Or(p.ID, p.Name+"@"+marketplace.Name),
				Name:        p.Name,
				Marketplace: marketplace.Name,
				Version:     cmp.Or(p.Version, p.LocalVersion),
				Path:        p.Path,
				Enabled:     isOn(p.Enabled),
				remote:      p.Source.Type == "remote",
			}
			if enabled, ok := overrides.Object(plugin.ID).Get("enabled").(bool); ok {
				plugin.Enabled = enabled
			}
			catalogue.Plugins = append(catalogue.Plugins, plugin)
		}
	}
	for _, failure := range installed.Errors {
		catalogue.warn("Codex marketplace could not load: %s", failure.text())
	}
	if !includeSkills {
		return catalogue, nil
	}
	c.loadRemotePlugins(&catalogue)
	return catalogue, c.listSkills(&catalogue)
}

func (c *Catalogue) warn(format string, args ...any) {
	c.Warnings = append(c.Warnings, fmt.Sprintf(format, args...))
}

// loadRemotePlugins reads each remote plugin, which is what puts its skills in the catalogue.
func (c *CodexClient) loadRemotePlugins(catalogue *Catalogue) {
	failures := make([]error, len(catalogue.Plugins))
	slots := make(chan struct{}, 6)
	var group sync.WaitGroup
	for i, plugin := range catalogue.Plugins {
		if !plugin.Enabled || !plugin.remote {
			continue
		}
		group.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			failures[i] = c.call("plugin/read", map[string]any{"remoteMarketplaceName": plugin.Marketplace, "pluginName": plugin.Name}, nil)
		})
	}
	group.Wait()
	for i, err := range failures {
		if err != nil {
			catalogue.Plugins[i].Enabled = false
			catalogue.warn("Codex %s skills could not load: %s", catalogue.Plugins[i].Name, err)
		}
	}
}

func (c *CodexClient) listSkills(catalogue *Catalogue) error {
	var listed listedSkills
	if err := c.call("skills/list", map[string]any{"cwds": []string{c.Home}, "forceReload": true}, &listed); err != nil {
		return err
	}
	disabled := map[string]bool{}
	for _, plugin := range catalogue.Plugins {
		disabled[plugin.ID] = !plugin.Enabled
	}
	for _, entry := range listed.Data {
		for _, failure := range entry.Errors {
			catalogue.warn("Codex skill could not load: %s", failure.text())
		}
		for _, skill := range entry.Skills {
			catalogue.Skills = append(catalogue.Skills, NativeSkill{
				Name:     skill.Name,
				Path:     skill.Path,
				PluginID: skill.PluginID,
				Enabled:  isOn(skill.Enabled) && isOn(skill.PluginEnabled) && !disabled[skill.PluginID],
			})
		}
	}
	return nil
}
