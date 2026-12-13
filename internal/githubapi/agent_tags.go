package githubapi

import (
	"context"
	"fmt"
	"net/http"
)

func agentAutomationsRepoPath(repo Repository) string {
	return fmt.Sprintf("/agents/repos/%s/%s", escape(repo.Owner), escape(repo.Name))
}

func (c *Client) ListAgentAutomationTags(ctx context.Context, repo Repository) (AgentAutomationTagList, error) {
	items, err := listAllWrapped[AgentAutomationTag](ctx, c, agentAutomationsRepoPath(repo)+"/automation-tags", func() *AgentAutomationTagList { return &AgentAutomationTagList{} })
	if err != nil {
		return AgentAutomationTagList{}, err
	}
	return AgentAutomationTagList{TotalCount: len(items), Tags: items}, nil
}

func (c *Client) CreateAgentAutomationTag(ctx context.Context, repo Repository, name, description, key string) (AgentAutomationTag, error) {
	var result AgentAutomationTag
	err := c.doWithoutRetry(ctx, http.MethodPost, agentAutomationsRepoPath(repo)+"/automation-tags", map[string]string{"name": name, "description": description, "idempotency_key": key}, &result)
	return result, err
}
func (c *Client) UpdateAgentAutomationTag(ctx context.Context, repo Repository, tag AgentAutomationTag) (AgentAutomationTag, error) {
	var result AgentAutomationTag
	err := c.do(ctx, http.MethodPatch, agentAutomationsRepoPath(repo)+"/automation-tags/"+escape(tag.ID), map[string]string{"name": tag.Name, "description": tag.Description, "expected_tag_version": tag.Version}, &result)
	return result, err
}
func (c *Client) ListAgentAutomations(ctx context.Context, repo Repository) (AgentAutomationsList, error) {
	items, err := listAllWrapped[AgentAutomation](ctx, c, agentAutomationsRepoPath(repo)+"/automations?is_tag_membership_included=true", func() *AgentAutomationsList { return &AgentAutomationsList{} })
	if err != nil {
		return AgentAutomationsList{}, err
	}
	return AgentAutomationsList{TotalCount: len(items), Automations: items}, nil
}

func (c *Client) GetAutomationConfiguration(ctx context.Context, repo Repository) (AutomationConfiguration, error) {
	var result AutomationConfiguration
	err := c.do(ctx, http.MethodGet, agentAutomationsRepoPath(repo)+"/automations/configuration", nil, &result)
	return result, err
}
func (c *Client) SetAgentAutomationTag(ctx context.Context, repo Repository, automationID, tagID, version string) (AgentAutomationMembership, error) {
	var result AgentAutomationMembership
	err := c.do(ctx, http.MethodPut, agentAutomationsRepoPath(repo)+"/automations/"+escape(automationID)+"/tags/"+escape(tagID), map[string]string{"expected_tag_membership_version": version}, &result)
	return result, err
}
