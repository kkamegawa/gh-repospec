package refresh

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Retain local entries missing from a partial import. Rewrite only changed
// entries, using their original positions so duplicate display names are safe.
type SequenceChange[T any] struct {
	Entries     []T
	Updated     []int
	UpdatedKeys []string
	AddedKeys   []string
	original    int
}

func mergeSequence[T any](current, live []T, match func(T, T) bool, key func(T) string) *SequenceChange[T] {
	if current == nil || len(live) == 0 {
		return nil
	}
	change := SequenceChange[T]{Entries: slices.Clone(current), original: len(current)}
	used := make([]bool, len(live))
	for i, old := range current {
		idx := -1
		for j, v := range live {
			if !match(old, v) {
				continue
			}
			if idx >= 0 || used[j] {
				return nil
			}
			idx = j
		}
		if idx < 0 {
			continue
		}
		used[idx] = true
		// JSON normalizes the numeric types from the YAML and REST decoders.
		a, err := json.Marshal(old)
		if err != nil {
			return nil
		}
		b, err := json.Marshal(live[idx])
		if err != nil {
			return nil
		}
		if !bytes.Equal(a, b) {
			change.Entries[i] = live[idx]
			change.Updated = append(change.Updated, i)
			change.UpdatedKeys = append(change.UpdatedKeys, key(live[idx]))
		}
	}
	for i, v := range live {
		if !used[i] {
			change.Entries = append(change.Entries, v)
			change.AddedKeys = append(change.AddedKeys, key(v))
		}
	}
	if len(change.Updated) == 0 && len(change.Entries) == len(current) {
		return nil
	}
	return &change
}

// entryContentEnd returns where the block sequence entry starting at start
// (its dash) really ends. The span reaches up to the next entry or key, so it
// also covers blank lines and comments that describe what follows. A comment
// indented deeper than the dash still belongs to the entry.
func entryContentEnd(source []byte, start, end int) int {
	dashColumn := start - (bytes.LastIndexByte(source[:start], '\n') + 1)
	end = trimTrailingBlank(source, start, end)
	for end > start {
		lineEnd := end
		if source[lineEnd-1] == '\n' {
			lineEnd--
		}
		lineStart := bytes.LastIndexByte(source[:lineEnd], '\n') + 1
		if lineStart <= start {
			break
		}
		line := source[lineStart:lineEnd]
		text := bytes.TrimLeft(line, " \t")
		if len(text) > 0 && (text[0] != '#' || len(line)-len(text) > dashColumn) {
			break
		}
		end = lineStart
	}
	return end
}

func sequenceEdits[T any](source []byte, top []fieldSpan, parent, key string, change *SequenceChange[T]) ([]replacement, error) {
	section, ok := findField(top, parent)
	if !ok {
		return nil, fmt.Errorf("missing %s", parent)
	}
	m, ok := asBlockMapping(section.valueNode)
	if !ok {
		return nil, fmt.Errorf("expected block mapping for %s", parent)
	}
	field, ok := findField(mappingFieldSpans(source, m, section.bodyStart(), section.end), key)
	if !ok {
		return nil, fmt.Errorf("missing %s.%s", parent, key)
	}
	seq, ok := asSequence(field.valueNode)
	if !ok {
		return nil, fmt.Errorf("expected %s sequence", key)
	}
	spans := sequenceEntrySpans(source, seq, field.bodyStart(), field.end)
	if len(spans) != change.original {
		return nil, fmt.Errorf("unexpected %s entry count", key)
	}
	indent := sequenceIndent(source, spans, field)
	var edits []replacement
	for _, i := range change.Updated {
		span := spans[i]
		block, err := renderRulesetBlock(indent, change.Entries[i])
		if err != nil {
			return nil, err
		}
		edits = append(edits, replacement{Start: span.start, End: entryContentEnd(source, span.start, span.end), Text: []byte(strings.TrimPrefix(block, indent))})
	}
	var extra strings.Builder
	for _, entry := range change.Entries[change.original:] {
		block, err := renderRulesetBlock(indent, entry)
		if err != nil {
			return nil, err
		}
		extra.WriteString(block)
	}
	if extra.Len() > 0 {
		if len(spans) == 0 {
			start, end, err := emptyFlowSequenceSpan(source, field.valueNode)
			if err != nil {
				return nil, err
			}
			edits = append(edits, replacement{Start: start, End: end, Text: []byte("\n" + strings.TrimSuffix(extra.String(), "\n"))})
		} else {
			last := spans[len(spans)-1]
			at := entryContentEnd(source, last.start, last.end)
			text := extra.String()
			if at > 0 && source[at-1] != '\n' {
				text = "\n" + text
			}
			edits = append(edits, replacement{Start: at, End: at, Text: []byte(text)})
		}
	}
	return edits, nil
}
