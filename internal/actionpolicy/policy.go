// Package actionpolicy converts repository Actions policies without dropping undeclared rules.
package actionpolicy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

// Decode rejects API shapes that cannot be written back without loss.
func Decode(p githubapi.ActionsPolicy) (config.ActionsPolicyConfig, error) {
	c := config.ActionsPolicyConfig{Name: p.Name, Enforcement: p.Enforcement}
	if p.SourceType != "Repository" || p.ID <= 0 {
		return c, errors.New("missing repository policy identity")
	}
	if len(p.Conditions) > 0 {
		path, ok := p.Conditions["workflow_path"]
		if !ok || path == nil || len(p.Conditions) != 1 {
			return c, errors.New("unsupported policy conditions")
		}
		if err := decodeStrict(path, &c.WorkflowPath); err != nil {
			return c, err
		}
	}
	for _, r := range p.Rules {
		if _, ok := r["type"]; !ok || len(r) > 2 || (len(r) == 2 && r["parameters"] == nil) {
			return c, errors.New("unsupported policy rule fields")
		}
	}
	if err := decodeStrict(p.Rules, &c.Rules); err != nil {
		return c, err
	}
	normalizeActorIDs(c.Rules)
	return c, config.ValidateActionsPolicy(c)
}

// normalizeActorIDs turns the float64 IDs produced by the JSON decoder into
// integers, so YAML output never renders them in exponent notation.
func normalizeActorIDs(rules []config.RulesetRule) {
	const maxExactInteger = 1<<53 - 1
	for _, rule := range rules {
		actors, _ := rule.Parameters["allowed_actors"].([]any)
		for _, raw := range actors {
			actor, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if id, ok := actor["id"].(float64); ok && id == math.Trunc(id) && math.Abs(id) <= maxExactInteger {
				actor["id"] = int64(id)
			}
		}
	}
}

func decodeStrict(value, target any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode(target)
}

// Merge builds an update payload while retaining existing fields omitted by the desired configuration.
func Merge(desired config.ActionsPolicyConfig, existing *githubapi.ActionsPolicy) (githubapi.ActionsPolicy, bool, error) {
	out := githubapi.ActionsPolicy{Name: desired.Name, Enforcement: desired.Enforcement}
	changed := existing == nil
	if existing != nil {
		current, err := Decode(*existing)
		if err != nil {
			return out, false, fmt.Errorf("cannot safely update policy: %w", err)
		}
		changed = current.Enforcement != desired.Enforcement
		if w := desired.WorkflowPath; w != nil {
			old := current.WorkflowPath
			changed = changed || old == nil || !slices.Equal(w.Include, old.Include) || !slices.Equal(w.Exclude, old.Exclude)
		}
		out.Rules = slices.Clone(existing.Rules)
	}
	if w := desired.WorkflowPath; w != nil {
		out.Conditions = map[string]any{"workflow_path": map[string]any{"include": append([]string{}, w.Include...), "exclude": append([]string{}, w.Exclude...)}}
	} else if existing != nil {
		out.Conditions = existing.Conditions
	}
	for _, rule := range desired.Rules {
		r := map[string]any{"type": rule.Type}
		if rule.Parameters != nil {
			r["parameters"] = rule.Parameters
		}
		idx := slices.IndexFunc(out.Rules, func(item map[string]any) bool { return item["type"] == rule.Type })
		if idx < 0 {
			out.Rules = append(out.Rules, r)
			changed = true
			continue
		}
		before, err := json.Marshal(out.Rules[idx])
		if err != nil {
			return out, false, err
		}
		after, err := json.Marshal(r)
		if err != nil {
			return out, false, err
		}
		if !bytes.Equal(before, after) {
			out.Rules[idx] = r
			changed = true
		}
	}
	return out, changed, nil
}
