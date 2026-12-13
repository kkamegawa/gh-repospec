package planner

import (
	"context"
	"fmt"

	"github.com/kkamegawa/gh-repospec/internal/actionpolicy"
	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

type policyService interface {
	ListActionsPolicies(context.Context, githubapi.Repository) ([]githubapi.ActionsPolicy, error)
	CreateActionsPolicy(context.Context, githubapi.Repository, githubapi.ActionsPolicy) (githubapi.ActionsPolicy, error)
	UpdateActionsPolicy(context.Context, githubapi.Repository, int64, githubapi.ActionsPolicy) (githubapi.ActionsPolicy, error)
}

type policyWrite struct {
	id      int64
	request githubapi.ActionsPolicy
}

func reconcilePolicies(ctx context.Context, service Service, repo githubapi.Repository, actions *config.ActionsConfig, plan *Plan) error {
	if actions == nil || len(actions.Policies) == 0 {
		return nil
	}
	api, ok := service.(policyService)
	if !ok {
		return fmt.Errorf("repository Actions policies API unavailable")
	}
	var live []githubapi.ActionsPolicy
	if plan == nil || plan.Exists {
		var err error
		live, err = api.ListActionsPolicies(ctx, repo)
		if err != nil {
			return fmt.Errorf("list Actions policies: %w", err)
		}
	}
	var writes []policyWrite
	for _, desired := range actions.Policies {
		var current *githubapi.ActionsPolicy
		for i := range live {
			if live[i].Name != desired.Name || live[i].SourceType == "Organization" || live[i].SourceType == "Enterprise" {
				continue
			}
			if current != nil {
				return fmt.Errorf("ambiguous Actions policy %q", desired.Name)
			}
			current = &live[i]
		}
		payload, changed, err := actionpolicy.Merge(desired, current)
		if err != nil {
			return fmt.Errorf("repository Actions policy %q: %w", desired.Name, err)
		}
		state := ChangeCreate
		var id int64
		if current != nil {
			id = current.ID
			state = ChangeUpdate
		}
		if !changed {
			state = ChangeNoop
		}
		if plan != nil {
			plan.Changes = append(plan.Changes, Change{Stage: StageSettings, Resource: "actions.policies." + desired.Name, State: state, Summary: "repository Actions policy"})
		} else if changed {
			writes = append(writes, policyWrite{id, payload})
		}
	}
	for _, w := range writes {
		var err error
		if w.id == 0 {
			_, err = api.CreateActionsPolicy(ctx, repo, w.request)
		} else {
			_, err = api.UpdateActionsPolicy(ctx, repo, w.id, w.request)
		}
		if err != nil {
			return fmt.Errorf("write Actions policy %q: %w", w.request.Name, err)
		}
	}
	return nil
}

func planPolicies(ctx context.Context, service Service, plan *Plan, cfg *config.Config) {
	if err := reconcilePolicies(ctx, service, plan.Repository, cfg.Actions, plan); err != nil {
		plan.Changes = append(plan.Changes, Change{Stage: StageSettings, Resource: "actions.policies", State: ChangeBlocked, Summary: err.Error()})
	}
}
