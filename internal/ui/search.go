package ui

import "strings"

func (m *Model) recomputeSearchHits() {
	m.searchHits = m.searchHits[:0]
	p := m.p()
	if p == nil || strings.TrimSpace(m.searchQ) == "" {
		m.searchAt = 0
		return
	}
	for i := range p.filtered {
		m.searchHits = append(m.searchHits, i)
	}
	if m.searchAt >= len(m.searchHits) {
		m.searchAt = max(0, len(m.searchHits)-1)
	}
}
