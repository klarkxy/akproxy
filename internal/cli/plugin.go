package cli

import (
	"fmt"

	"akproxy/internal/plugins"
	"akproxy/internal/termsafe"
	"github.com/spf13/cobra"
)

func (c *commandLine) pluginCommand() *cobra.Command {
	const short = "List installed plugins and their load status on the connected host"
	run := func([]string) error {
		var items []plugins.Summary
		if err := c.client.Call(c.ctx, "plugins", nil, &items); err != nil {
			return err
		}
		return c.printPlugins(items)
	}
	cmd := command("plugin", short, cobra.NoArgs, run)
	cmd.Aliases = []string{"plugins"}
	cmd.AddCommand(command("list", short, cobra.NoArgs, run))
	return cmd
}

func (c *commandLine) printPlugins(items []plugins.Summary) error {
	if c.json {
		if items == nil {
			items = []plugins.Summary{}
		}
		return c.print(items)
	}
	en := c.english()
	if len(items) == 0 {
		return c.print(tr(en, "尚未安装插件", "No plugins installed"))
	}
	for _, p := range items {
		state := tr(en, "已停用", "disabled")
		if p.Loaded {
			state = tr(en, "已加载", "loaded")
		} else if p.Enabled {
			state = tr(en, "已启用但未加载", "enabled but not loaded")
		}
		if _, err := fmt.Fprintf(c.out, "%s  %s  %s\n", termsafe.Line(p.Package), termsafe.Line(p.Version), state); err != nil {
			return err
		}
	}
	return nil
}
