// SPDX-License-Identifier: GPL-3.0-only

package tui

import tea "github.com/charmbracelet/bubbletea"

type analysisState struct{}
type analysisCompletion struct{}

func (*model) applyAnalysis(tea.Msg) (bool, tea.Cmd) { return false, nil }
func (*model) loadAnalysis() tea.Cmd                 { return nil }
func (model) analysisCount() int                     { return 0 }
func (model) analysisBusy() bool                     { return false }
func (*model) analysisKey(string) (bool, tea.Cmd)    { return false, nil }
func (model) analysisRows() []string                 { return nil }
