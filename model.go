package main

import "github.com/lxn/walk"

// Column indices for the rules table.
const (
	colNamespace   = 0
	colNameServers = 1
	colComment     = 2
	colRuleID      = 3
)

// RulesModel is the data model for walk.TableView.
type RulesModel struct {
	walk.TableModelBase
	rules []NRPTRule
}

func NewRulesModel() *RulesModel {
	return &RulesModel{}
}

// RowCount returns the number of rules.
func (m *RulesModel) RowCount() int {
	return len(m.rules)
}

// Value returns the cell value for TableView.
func (m *RulesModel) Value(row, col int) interface{} {
	if row < 0 || row >= len(m.rules) {
		return nil
	}
	r := m.rules[row]
	switch col {
	case colNamespace:
		return r.Namespace
	case colNameServers:
		return r.NameServers
	case colComment:
		return r.Comment
	case colRuleID:
		return r.Name
	}
	return nil
}

// SetRules replaces the rule list and notifies the TableView.
func (m *RulesModel) SetRules(rules []NRPTRule) {
	m.rules = rules
	m.PublishRowsReset()
}

// RuleAt returns the rule at the given row index.
func (m *RulesModel) RuleAt(index int) *NRPTRule {
	if index < 0 || index >= len(m.rules) {
		return nil
	}
	return &m.rules[index]
}
