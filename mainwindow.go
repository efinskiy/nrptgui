package main

import (
	"fmt"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

func runApp() error {
	var mw *walk.MainWindow
	var tv *walk.TableView
	var sbText *walk.StatusBarItem
	// sbText requires a double pointer in declarative.StatusBarItem.AssignTo

	model := NewRulesModel()

	// refresh loads rules from the system and updates the table.
	refresh := func() {
		if sbText != nil {
			sbText.SetText("Loading rules...")
		}
		rules, err := ListRules()
		if err != nil {
			walk.MsgBox(mw, "Error", "Failed to load NRPT rules:\n"+err.Error(),
				walk.MsgBoxIconError)
			if sbText != nil {
				sbText.SetText("Error loading rules")
			}
			return
		}
		model.SetRules(rules)
		if sbText != nil {
			sbText.SetText(fmt.Sprintf("Rules loaded: %d", len(rules)))
		}
	}

	addRule := func() {
		dlg := &AddRuleDialog{}
		result, err := dlg.Run(mw)
		if err != nil {
			walk.MsgBox(mw, "Error", "Dialog error:\n"+err.Error(), walk.MsgBoxIconError)
			return
		}
		if result != walk.DlgCmdOK {
			return
		}
		if err := AddRule(dlg.Namespace, dlg.NameServers, dlg.Comment); err != nil {
			walk.MsgBox(mw, "Add Rule Error", err.Error(), walk.MsgBoxIconError)
			return
		}
		refresh()
	}

	deleteRule := func() {
		idx := tv.CurrentIndex()
		if idx < 0 {
			walk.MsgBox(mw, "Information", "Please select a rule to delete.", walk.MsgBoxIconInformation)
			return
		}
		rule := model.RuleAt(idx)
		if rule == nil {
			return
		}
		msg := fmt.Sprintf("Delete rule for namespace:\n%s\n\nID: %s\n\nContinue?",
			rule.Namespace, rule.Name)
		if walk.MsgBox(mw, "Confirm Delete", msg,
			walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) != walk.DlgCmdYes {
			return
		}
		if err := DeleteRule(rule.Name); err != nil {
			walk.MsgBox(mw, "Delete Error", err.Error(), walk.MsgBoxIconError)
			return
		}
		refresh()
	}

	decl := MainWindow{
		AssignTo: &mw,
		Title:    "NRPT Manager — Name Resolution Policy Table",
		Size:     Size{Width: 1000, Height: 560},
		Layout:   VBox{MarginsZero: true},
		MenuItems: []MenuItem{
			Menu{
				Text: "&Rules",
				Items: []MenuItem{
					Action{
						Text:        "Add Rule\tIns",
						OnTriggered: addRule,
					},
					Action{
						Text:        "Delete Rule\tDel",
						OnTriggered: deleteRule,
					},
					Separator{},
					Action{
						Text:        "Refresh\tF5",
						OnTriggered: refresh,
					},
					Separator{},
					Action{
						Text:        "Exit",
						OnTriggered: func() { mw.Close() },
					},
				},
			},
			Menu{
				Text: "&Help",
				Items: []MenuItem{
					Action{
						Text: "About",
						OnTriggered: func() {
							walk.MsgBox(mw, "About",
								"NRPT Manager\n\nA tool for managing Windows Name Resolution\nPolicy Table (NRPT) rules.\n\nRequires administrator privileges.",
								walk.MsgBoxIconInformation)
						},
					},
				},
			},
		},
		ToolBar: ToolBar{
			ButtonStyle: ToolBarButtonTextOnly,
			Items: []MenuItem{
				Action{
					Text:        "  Add  ",
					OnTriggered: addRule,
				},
				Separator{},
				Action{
					Text:        "  Delete  ",
					OnTriggered: deleteRule,
				},
				Separator{},
				Action{
					Text:        "  Refresh  ",
					OnTriggered: refresh,
				},
			},
		},
		Children: []Widget{
			TableView{
				AssignTo:            &tv,
				AlternatingRowBG:    true,
				ColumnsOrderable:    true,
				MultiSelection:      false,
				LastColumnStretched: true,
				Columns: []TableViewColumn{
					{Title: "Namespace (DNS suffix)", Width: 240},
					{Title: "DNS Servers",            Width: 200},
					{Title: "Comment",                Width: 200},
					{Title: "Rule ID (GUID)",         Width: 300},
				},
				Model: model,
				OnItemActivated: func() {
					// Double-click shows full rule details
					idx := tv.CurrentIndex()
					rule := model.RuleAt(idx)
					if rule == nil {
						return
					}
					info := fmt.Sprintf(
						"Namespace:   %s\nDNS Servers: %s\nComment:     %s\nRule ID:     %s",
						rule.Namespace, rule.NameServers, rule.Comment, rule.Name,
					)
					walk.MsgBox(mw, "Rule Details", info, walk.MsgBoxIconInformation)
				},
			},
		},
		StatusBarItems: []StatusBarItem{
			{
				AssignTo: &sbText,
				Text:     "Ready",
				Width:    400,
			},
		},
	}

	if err := decl.Create(); err != nil {
		return fmt.Errorf("failed to create main window: %w", err)
	}

	// Load rules immediately after the window is created.
	refresh()

	mw.Run()
	return nil
}
