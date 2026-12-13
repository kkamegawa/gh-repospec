package importer

import (
	"context"
	"fmt"
	"sort"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

// importAgents fetches agent variables and secret names. Agent file paths
// (mcpConfigPath, instructionsPath, customAgentsPath, skillsPath) are local
// intent no repository state implies and are never inferred. The result is
// nil when there are no agent variables at all, so an import of a repository
// with no Copilot coding agent configuration does not declare an empty
// agents section.
func importAgents(ctx context.Context, reader Reader, repository githubapi.Repository) (*config.AgentsConfig, []Diagnostic, error) {
	variables, err := reader.ListAgentVariables(ctx, repository)
	if err != nil {
		return nil, nil, fmt.Errorf("list agent variables for %s: %w", repository, err)
	}
	cfg := &config.AgentsConfig{}
	for _, variable := range variables.Variables {
		cfg.Variables = append(cfg.Variables, config.VariableRef{Name: variable.Name, Value: variable.Value})
	}
	sort.Slice(cfg.Variables, func(i, j int) bool { return cfg.Variables[i].Name < cfg.Variables[j].Name })

	secrets, err := reader.ListAgentSecrets(ctx, repository)
	if err != nil {
		return nil, nil, fmt.Errorf("list agent secrets for %s: %w", repository, err)
	}
	var diagnostics []Diagnostic
	for _, secret := range secrets.Secrets {
		diagnostics = append(diagnostics, secretDiagnostic("agents.secret."+secret.Name))
	}
	tags, tagErr := reader.ListAgentAutomationTags(ctx, repository)
	if tagErr == nil && len(tags.Tags) > 0 {
		automations, automationErr := reader.ListAgentAutomations(ctx, repository)
		if automationErr != nil {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
			diagnostics = append(diagnostics, Diagnostic{Resource: "agents.automationTags", Message: "automation membership could not be read; tags omitted"})
		} else {
			membershipIncomplete := false
			for _, automation := range automations.Automations {
				if automation.TagIDs == nil || automation.UnavailableTagIDs == nil || automation.TagMembershipVersion == "" || len(automation.UnavailableTagIDs) > 0 {
					membershipIncomplete = true
				}
			}
			for _, tag := range tags.Tags {
				description := tag.Description
				entry := config.AutomationTagConfig{ID: tag.ID, Name: tag.Name, Description: &description, MembershipIncomplete: membershipIncomplete}
				for _, automation := range automations.Automations {
					for _, id := range automation.TagIDs {
						if id == tag.ID {
							entry.AutomationIDs = append(entry.AutomationIDs, automation.ID)
						}
					}
				}
				if membershipIncomplete {
					diagnostics = append(diagnostics, Diagnostic{Resource: "agents.automationTag." + tag.ID, Message: "automation membership data is incomplete"})
				}
				cfg.AutomationTags = append(cfg.AutomationTags, entry)
			}
		}
	} else if tagErr != nil {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		diagnostics = append(diagnostics, Diagnostic{Resource: "agents.automationTags", Message: "tag catalog could not be read; tags omitted"})
	}

	if len(cfg.Variables) == 0 && len(cfg.AutomationTags) == 0 {
		return nil, diagnostics, nil
	}
	return cfg, diagnostics, nil
}
