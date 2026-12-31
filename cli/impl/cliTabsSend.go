package impl

import (
	"ffsyncclient/cli"
	"ffsyncclient/consts"
	"ffsyncclient/fferr"
	"ffsyncclient/goext/langext"
	"ffsyncclient/models"
	"fmt"
	"strings"
)

type CLIArgumentsTabsSend struct {
	Device string
	URL    string
	Title  *string

	CLIArgumentsTabsUtil
}

func NewCLIArgumentsTabsSend() *CLIArgumentsTabsSend {
	return &CLIArgumentsTabsSend{
		Title: nil,
	}
}

func (a *CLIArgumentsTabsSend) Mode() cli.Mode {
	return cli.ModeTabsSend
}

func (a *CLIArgumentsTabsSend) PositionArgCount() (*int, *int) {
	return langext.Ptr(2), langext.Ptr(2)
}

func (a *CLIArgumentsTabsSend) AvailableOutputFormats() []cli.OutputFormat {
	return []cli.OutputFormat{cli.OutputFormatText}
}

func (a *CLIArgumentsTabsSend) ShortHelp() [][]string {
	return [][]string{
		{"ffsclient tabs send <device> <url>", "Send a tab to another device (<device> is either a device-id or a device-name)"},
		{"          [--title <title>]", "The title of the tab (default: the url)"},
	}
}

func (a *CLIArgumentsTabsSend) FullHelp() []string {
	return []string{
		"$> ffsclient tabs send <device> <url> [--title <title>]",
		"",
		"Send a tab to another device",
		"",
		"The <device> can be either the ID or the (case-insensitive) name of a device, use `ffsclient devices` to list all devices.",
		"The <url> must be a full URL, including the schema (eg https://example.org).",
		"If no --title is supplied the url is also used as the title.",
		"",
		"If the device is not found, the name is ambiguous or the device cannot receive tabs, the programm returns with exitcode [86].",
	}
}

func (a *CLIArgumentsTabsSend) Init(positionalArgs []string, optionArgs []cli.ArgumentTuple) error {
	a.Device = positionalArgs[0]
	a.URL = positionalArgs[1]

	if !urlSchemaRegex.MatchString(a.URL) {
		return fferr.DirectOutput.New("The URL '" + a.URL + "' must include a schema (eg https://)")
	}

	for _, arg := range optionArgs {
		if arg.Key == "title" && arg.Value != nil {
			a.Title = langext.Ptr(*arg.Value)
			continue
		}
		return fferr.DirectOutput.New("Unknown argument: " + arg.Key)
	}

	return nil
}

func (a *CLIArgumentsTabsSend) Execute(ctx *cli.FFSContext) error {
	ctx.PrintVerbose("[Send Tab]")
	ctx.PrintVerbose("")
	ctx.PrintVerboseKV("Device", a.Device)
	ctx.PrintVerboseKV("URL", a.URL)

	if langext.Coalesce(ctx.Opt.Format, cli.OutputFormatText) != cli.OutputFormatText {
		return fferr.NewDirectOutput(consts.ExitcodeUnsupportedOutputFormat, "Unsupported output-format: "+ctx.Opt.Format.String())
	}

	// ========================================================================

	client, session, err := a.InitClient(ctx)
	if err != nil {
		return err
	}

	// ========================================================================

	devices, err := client.ListDevices(ctx, session)
	if err != nil {
		return err
	}

	device, err := a.findDevice(devices)
	if err != nil {
		return err
	}

	notified, err := client.SendTab(ctx, session, device, langext.Coalesce(a.Title, a.URL), a.URL)
	if err != nil {
		return err
	}

	// ========================================================================

	if notified {
		ctx.PrintPrimaryOutput("Tab sent to " + device.Name)
	} else {
		ctx.PrintPrimaryOutput("Tab queued for " + device.Name + " (the device could not be notified and will receive it on its next sync)")
	}

	return nil
}

func (a *CLIArgumentsTabsSend) findDevice(devices []models.Device) (models.Device, error) {
	matches := make([]models.Device, 0, 1)
	for _, v := range devices {
		if v.ID == a.Device {
			matches = []models.Device{v}
			break
		}
		if strings.EqualFold(v.Name, a.Device) {
			matches = append(matches, v)
		}
	}

	if len(matches) == 0 {
		return models.Device{}, fferr.NewDirectOutput(consts.ExitcodeInvalidTargetDevice, "Device '"+a.Device+"' not found")
	}

	if len(matches) > 1 {
		return models.Device{}, fferr.NewDirectOutput(consts.ExitcodeInvalidTargetDevice, fmt.Sprintf("Found %d devices with the name '%s', use the device-id instead", len(matches), a.Device))
	}

	if !matches[0].CanReceiveTabs() {
		return models.Device{}, fferr.NewDirectOutput(consts.ExitcodeInvalidTargetDevice, "Device '"+matches[0].Name+"' cannot receive tabs")
	}

	return matches[0], nil
}
