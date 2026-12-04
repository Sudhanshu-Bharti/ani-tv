package ui

import tea "charm.land/bubbletea/v2"

// Temporary until Tasks 6-8 land.
type stub struct{ name string }

func (s *stub) Update(tea.Msg) (screen, tea.Cmd) { return s, nil }
func (s *stub) View(w, h int) string             { return s.name }
func (s *stub) Hints() string                    { return "" }

func newLibraryView(m *Model) screen               { return &stub{"Library"} }
func (m *Model) startPlay(p playMsg) tea.Cmd       { return nil }
func (m *Model) afterBroadcast(msg tea.Msg) tea.Cmd { return nil }
