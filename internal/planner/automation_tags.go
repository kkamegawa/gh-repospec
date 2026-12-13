package planner

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

type automationTagAPI interface {
	GetAutomationConfiguration(context.Context, githubapi.Repository) (githubapi.AutomationConfiguration, error)
	ListAgentAutomationTags(context.Context, githubapi.Repository) (githubapi.AgentAutomationTagList, error)
	CreateAgentAutomationTag(context.Context, githubapi.Repository, string, string, string) (githubapi.AgentAutomationTag, error)
	UpdateAgentAutomationTag(context.Context, githubapi.Repository, githubapi.AgentAutomationTag) (githubapi.AgentAutomationTag, error)
	ListAgentAutomations(context.Context, githubapi.Repository) (githubapi.AgentAutomationsList, error)
	SetAgentAutomationTag(context.Context, githubapi.Repository, string, string, string) (githubapi.AgentAutomationMembership, error)
}

type tagWrite struct {
	tag     githubapi.AgentAutomationTag
	state   ChangeState
	members []githubapi.AgentAutomation
}

func prepareTag(want config.AutomationTagConfig, catalog []githubapi.AgentAutomationTag, members []githubapi.AgentAutomation) (tagWrite, error) {
	var w tagWrite
	for _, t := range catalog {
		if want.ID != "" && t.ID != want.ID || want.ID == "" && t.Name != want.Name {
			continue
		}
		if w.tag.ID != "" || t.ID == "" || t.Version == "" {
			return w, fmt.Errorf("ambiguous or incomplete automation tag %q", want.Name)
		}
		w.tag = t
	}
	if want.ID != "" && w.tag.ID == "" {
		return w, fmt.Errorf("automation tag ID %q is unavailable", want.ID)
	}
	w.state = ChangeNoop
	if w.tag.ID == "" {
		w.state = ChangeCreate
	} else if w.tag.Name != want.Name || want.Description != nil && *want.Description != w.tag.Description {
		w.state = ChangeUpdate
	}
	w.tag.Name = want.Name
	if want.Description != nil {
		w.tag.Description = *want.Description
	}
	for _, id := range want.AutomationIDs {
		idx := slices.IndexFunc(members, func(a githubapi.AgentAutomation) bool { return a.ID == id })
		if idx < 0 {
			return w, fmt.Errorf("automation %q unavailable", id)
		}
		a := members[idx]
		if a.TagMembershipVersion == "" || a.TagIDs == nil || a.UnavailableTagIDs == nil || len(a.UnavailableTagIDs) > 0 || len(a.TagIDs) > 1 || len(a.TagIDs) == 1 && a.TagIDs[0] != w.tag.ID {
			return w, fmt.Errorf("hidden, incomplete or conflicting membership for %q", id)
		}
		if len(a.TagIDs) == 0 {
			w.members = append(w.members, a)
		}
	}
	return w, nil
}

// Recompute the complete change set on apply before using optimistic versions.
func reconcileTags(ctx context.Context, svc Service, repo githubapi.Repository, tags []config.AutomationTagConfig, plan *Plan) error {
	if len(tags) == 0 {
		return nil
	}
	api, ok := svc.(automationTagAPI)
	if !ok {
		return fmt.Errorf("automation tag API unavailable")
	}
	list, err := api.ListAgentAutomationTags(ctx, repo)
	if err != nil {
		return fmt.Errorf("list automation tags: %w", err)
	}
	var members githubapi.AgentAutomationsList
	if slices.ContainsFunc(tags, func(t config.AutomationTagConfig) bool { return len(t.AutomationIDs) > 0 }) {
		members, err = api.ListAgentAutomations(ctx, repo)
		if err != nil {
			return fmt.Errorf("read automation memberships: %w", err)
		}
	}
	var writes []tagWrite
	needsWrite := false
	seen := map[string]bool{}
	for _, want := range tags {
		w, err := prepareTag(want, list.Tags, members.Automations)
		if err != nil {
			return err
		}
		if w.tag.ID != "" && seen[w.tag.ID] {
			return fmt.Errorf("automation tag %q declared twice", want.Name)
		}
		seen[w.tag.ID] = true
		needsWrite = needsWrite || w.state != ChangeNoop || len(w.members) > 0
		writes = append(writes, w)
	}
	// Converged tags need no write, so they must not require the management
	// capability.
	if needsWrite {
		caps, err := api.GetAutomationConfiguration(ctx, repo)
		if err != nil {
			return fmt.Errorf("read automation configuration: %w", err)
		}
		if !caps.Enabled || !caps.CanManage {
			return fmt.Errorf("repository automations disabled or not manageable")
		}
	}
	if plan != nil {
		for i, w := range writes {
			state := w.state
			if state == ChangeNoop && len(w.members) > 0 {
				state = ChangeUpdate
			}
			plan.Changes = append(plan.Changes, Change{Stage: StageAutomation, Resource: "agents.automationTags." + tags[i].Name, State: state, Summary: "automation tag and declared memberships"})
		}
		return nil
	}
	for _, w := range writes {
		tag := w.tag
		switch w.state {
		case ChangeCreate:
			key := fmt.Sprintf("repospec-%x", sha256.Sum256([]byte(repo.String()+"\x00"+tag.Name)))
			tag, err = api.CreateAgentAutomationTag(ctx, repo, tag.Name, tag.Description, key)
		case ChangeUpdate:
			tag, err = api.UpdateAgentAutomationTag(ctx, repo, tag)
		}
		if err != nil {
			return fmt.Errorf("write automation tag %q: %w", w.tag.Name, err)
		}
		if tag.ID == "" || tag.Name != w.tag.Name || tag.Description != w.tag.Description || w.tag.ID != "" && tag.ID != w.tag.ID {
			return fmt.Errorf("unexpected automation tag returned for %q", w.tag.Name)
		}
		for _, a := range w.members {
			if _, err := api.SetAgentAutomationTag(ctx, repo, a.ID, tag.ID, a.TagMembershipVersion); err != nil {
				return fmt.Errorf("add automation %q to tag: %w", a.ID, err)
			}
		}
	}
	return nil
}
