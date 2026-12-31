package impl

import (
	"ffsyncclient/cli"
	"ffsyncclient/consts"
	"ffsyncclient/fferr"
	"ffsyncclient/goext/langext"
	"ffsyncclient/models"
)

type CLIArgumentsDevicesList struct {
	CLIArgumentsBaseUtil
}

func NewCLIArgumentsDevicesList() *CLIArgumentsDevicesList {
	return &CLIArgumentsDevicesList{}
}

func (a *CLIArgumentsDevicesList) Mode() cli.Mode {
	return cli.ModeDevicesList
}

func (a *CLIArgumentsDevicesList) PositionArgCount() (*int, *int) {
	return langext.Ptr(0), langext.Ptr(0)
}

func (a *CLIArgumentsDevicesList) AvailableOutputFormats() []cli.OutputFormat {
	return []cli.OutputFormat{cli.OutputFormatTable, cli.OutputFormatText, cli.OutputFormatJson, cli.OutputFormatXML, cli.OutputFormatCSV, cli.OutputFormatTSV}
}

func (a *CLIArgumentsDevicesList) ShortHelp() [][]string {
	return [][]string{
		{"ffsclient devices", "List all devices of the current account"},
	}
}

func (a *CLIArgumentsDevicesList) FullHelp() []string {
	return []string{
		"$> ffsclient devices",
		"",
		"List all devices that are connected to the current account",
		"",
		"Devices with SENDTAB = true can be used as a target for `ffsclient tabs send`",
	}
}

func (a *CLIArgumentsDevicesList) Init(positionalArgs []string, optionArgs []cli.ArgumentTuple) error {
	for _, arg := range optionArgs {
		return fferr.DirectOutput.New("Unknown argument: " + arg.Key)
	}

	return nil
}

func (a *CLIArgumentsDevicesList) Execute(ctx *cli.FFSContext) error {
	ctx.PrintVerbose("[List devices]")
	ctx.PrintVerbose("")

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

	// ========================================================================

	return a.printOutput(ctx, devices)
}

func (a *CLIArgumentsDevicesList) printOutput(ctx *cli.FFSContext, devices []models.Device) error {

	ofmt := langext.Coalesce(ctx.Opt.Format, cli.OutputFormatTable)
	switch ofmt {
	case cli.OutputFormatTable:
		table := make([][]string, 0, len(devices)+1)
		table = append(table, []string{"ID", "NAME", "TYPE", "CURRENT", "SENDTAB", "LAST ACCESS"})
		for _, v := range devices {
			table = append(table, a.tableRow(ctx, v))
		}

		ctx.PrintPrimaryOutputTable(table)
		return nil

	case cli.OutputFormatText:
		for _, v := range devices {
			ctx.PrintPrimaryOutput(v.ID + " " + v.Name)
		}
		return nil

	case cli.OutputFormatJson:
		json := langext.A{}
		for _, v := range devices {
			obj := langext.H{
				"id":              v.ID,
				"name":            v.Name,
				"type":            v.Type,
				"current":         v.IsCurrentDevice,
				"sendTab":         v.CanReceiveTabs(),
				"lastAccess":      nil,
				"lastAccess_unix": nil,
			}
			if v.LastAccess != nil {
				obj["lastAccess"] = fmtOptDate(ctx, v.LastAccess)
				obj["lastAccess_unix"] = v.LastAccess.Unix()
			}
			json = append(json, obj)
		}
		ctx.PrintPrimaryOutputJSON(json)
		return nil

	case cli.OutputFormatXML:
		type xmlentry struct {
			Name       string `xml:",chardata"`
			ID         string `xml:"ID,attr"`
			Type       string `xml:"Type,attr"`
			Current    bool   `xml:"Current,attr"`
			SendTab    bool   `xml:"SendTab,attr"`
			LastAccess string `xml:"LastAccess,omitempty,attr"`
		}
		type xml struct {
			Devices []xmlentry `xml:"Device"`
			XMLName struct{}   `xml:"Devices"`
		}

		node := xml{Devices: make([]xmlentry, 0, len(devices))}
		for _, v := range devices {
			node.Devices = append(node.Devices, xmlentry{
				Name:       v.Name,
				ID:         v.ID,
				Type:       v.Type,
				Current:    v.IsCurrentDevice,
				SendTab:    v.CanReceiveTabs(),
				LastAccess: fmtOptDate(ctx, v.LastAccess),
			})
		}
		ctx.PrintPrimaryOutputXML(node)
		return nil

	case cli.OutputFormatTSV:
		fallthrough
	case cli.OutputFormatCSV:
		table := make([][]string, 0, len(devices)+1)
		table = append(table, []string{"ID", "Name", "Type", "Current", "SendTab", "LastAccess"})
		for _, v := range devices {
			table = append(table, a.tableRow(ctx, v))
		}

		ctx.PrintPrimaryOutputCSV(table, ofmt == cli.OutputFormatTSV)
		return nil

	default:
		return fferr.NewDirectOutput(consts.ExitcodeUnsupportedOutputFormat, "Unsupported output-format: "+ctx.Opt.Format.String())
	}
}

func (a *CLIArgumentsDevicesList) tableRow(ctx *cli.FFSContext, v models.Device) []string {
	return []string{
		v.ID,
		v.Name,
		v.Type,
		langext.FormatBool(v.IsCurrentDevice, "true", "false"),
		langext.FormatBool(v.CanReceiveTabs(), "true", "false"),
		fmtOptDate(ctx, v.LastAccess),
	}
}
