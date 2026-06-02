package main

import (
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

// AddRuleDialog is the dialog for creating a new NRPT rule.
// After a successful close (DlgCmdOK) the Namespace, NameServers, and Comment fields are populated.
type AddRuleDialog struct {
	dialog      *walk.Dialog
	Namespace   string
	NameServers string
	Comment     string
}

func (d *AddRuleDialog) Run(owner walk.Form) (int, error) {
	var dlg *walk.Dialog
	var nsEdit, srvEdit, cmtEdit *walk.LineEdit
	var okBtn *walk.PushButton

	validate := func() bool {
		ns := strings.TrimSpace(nsEdit.Text())
		srv := strings.TrimSpace(srvEdit.Text())
		if ns == "" {
			walk.MsgBox(dlg, "Validation Error", "The Namespace field cannot be empty.", walk.MsgBoxIconWarning)
			nsEdit.SetFocus()
			return false
		}
		if srv == "" {
			walk.MsgBox(dlg, "Validation Error", "The DNS Servers field cannot be empty.", walk.MsgBoxIconWarning)
			srvEdit.SetFocus()
			return false
		}
		return true
	}

	result, err := Dialog{
		AssignTo:      &dlg,
		Title:         "Add NRPT Rule",
		DefaultButton: &okBtn,
		CancelButton:  nil,
		MinSize:       Size{Width: 460, Height: 220},
		Layout:        Grid{Columns: 2, Margins: Margins{Left: 16, Right: 16, Top: 12, Bottom: 12}, Spacing: 8},
		Children: []Widget{
			Label{Text: "Namespace:"},
			LineEdit{
				AssignTo:    &nsEdit,
				Text:        ".",
				ToolTipText: "DNS suffix, e.g. .corp.example.com or contoso.local",
				CueBanner:   ".corp.example.com",
			},

			Label{Text: "DNS Servers:"},
			LineEdit{
				AssignTo:    &srvEdit,
				ToolTipText: "DNS server addresses separated by commas or semicolons.\nExample: 10.0.0.1, 10.0.0.2",
				CueBanner:   "10.0.0.1, 10.0.0.2",
			},

			Label{Text: "Comment:"},
			LineEdit{
				AssignTo:    &cmtEdit,
				ToolTipText: "Optional description for this rule",
			},

			// Empty cell + buttons
			Label{},
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					HSpacer{},
					PushButton{
						AssignTo: &okBtn,
						Text:     "OK",
						OnClicked: func() {
							if !validate() {
								return
							}
							d.Namespace = strings.TrimSpace(nsEdit.Text())
							d.NameServers = strings.TrimSpace(srvEdit.Text())
							d.Comment = strings.TrimSpace(cmtEdit.Text())
							dlg.Accept()
						},
					},
					PushButton{
						Text: "Cancel",
						OnClicked: func() {
							dlg.Cancel()
						},
					},
				},
			},
		},
	}.Run(owner)

	return result, err
}
