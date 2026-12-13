package config

import (
	"fmt"
	"strings"
)

// ValidateActionsPolicy also guards conversion of policies read from GitHub.
func ValidateActionsPolicy(policy ActionsPolicyConfig) error {
	if strings.TrimSpace(policy.Name) == "" || !oneOf(policy.Enforcement, "active", "disabled") || len(policy.Rules) == 0 {
		return fmt.Errorf("actions.policies require name, active or disabled enforcement, and at least one rule")
	}
	if w := policy.WorkflowPath; w != nil {
		if len(w.Include)+len(w.Exclude) == 0 {
			return fmt.Errorf("actions policy %q has empty workflowPath", policy.Name)
		}
		for _, p := range w.Include {
			if strings.TrimSpace(p) == "" || p == "~ALL" && len(w.Include) != 1 {
				return fmt.Errorf("invalid workflow include pattern %q", p)
			}
		}
		for _, p := range w.Exclude {
			if strings.TrimSpace(p) == "" || p == "~ALL" {
				return fmt.Errorf("invalid workflow exclude pattern %q", p)
			}
		}
	}
	seen := map[string]bool{}
	for _, rule := range policy.Rules {
		if seen[rule.Type] || !validPolicyRule(rule) {
			return fmt.Errorf("actions policy %q has invalid or duplicate rule %q", policy.Name, rule.Type)
		}
		seen[rule.Type] = true
	}
	return nil
}

func validPolicyRule(rule RulesetRule) bool {
	if rule.Type == "require_lockfile" {
		return rule.Parameters == nil
	}
	if len(rule.Parameters) != 1 {
		return false
	}
	switch rule.Type {
	case "restrict_actions_actors":
		actors, ok := rule.Parameters["allowed_actors"].([]any)
		if !ok || len(actors) == 0 {
			return false
		}
		for _, raw := range actors {
			actor, ok := raw.(map[string]any)
			if !ok || len(actor) != 2 {
				return false
			}
			kind, _ := actor["type"].(string)
			if !oneOf(kind, "User", "Bot", "Team", "BusinessTeam", "EnterpriseTeam", "IntegrationInstallation", "App", "RepositoryRole") {
				return false
			}
			switch v := actor["id"].(type) {
			case int:
				if v <= 0 {
					return false
				}
			case int64:
				if v <= 0 {
					return false
				}
			case float64:
				if v <= 0 || v > 9007199254740991 || v != float64(int64(v)) {
					return false
				}
			default:
				return false
			}
		}
	case "restrict_action_events":
		events, ok := rule.Parameters["allowed_events"].([]any)
		if !ok || len(events) == 0 {
			return false
		}
		for _, raw := range events {
			event, _ := raw.(string)
			if !oneOf(event, "branch_protection_rule", "check_run", "check_suite", "create", "delete", "deployment", "deployment_status", "discussion", "discussion_comment", "fork", "gollum", "image_version", "issue_comment", "issues", "label", "merge_group", "milestone", "page_build", "project", "project_card", "project_column", "public", "pull_request", "pull_request_review", "pull_request_review_comment", "pull_request_target", "push", "registry_package", "release", "repository_dispatch", "schedule", "status", "watch", "workflow_call", "workflow_dispatch", "workflow_run") {
				return false
			}
		}
	default:
		return false
	}
	return true
}
