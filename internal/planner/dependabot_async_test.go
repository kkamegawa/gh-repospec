package planner

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/kkamegawa/gh-repospec/internal/config"
	"github.com/kkamegawa/gh-repospec/internal/githubapi"
)

type asyncAlertsService struct {
	*recordingService
	states   []bool
	reads    int
	accepted bool
	readErr  error
}

func (s *asyncAlertsService) SetVulnerabilityAlerts(context.Context, githubapi.Repository, bool) error {
	s.mutations = append(s.mutations, "dependabot-alerts")
	if s.accepted {
		return githubapi.ErrVulnerabilityAlertsAccepted
	}
	return nil
}

func (s *asyncAlertsService) GetVulnerabilityAlertsEnabled(context.Context, githubapi.Repository) (bool, error) {
	s.reads++
	s.mutations = append(s.mutations, "dependabot-alert-status")
	if s.readErr != nil {
		return false, s.readErr
	}
	if s.reads > len(s.states) {
		return false, nil
	}
	return s.states[s.reads-1], nil
}

func newAsyncAlertsService(states ...bool) *asyncAlertsService {
	return &asyncAlertsService{recordingService: &recordingService{fakeService: fakeService{
		repository: githubapi.RepositoryInfo{ID: 1, Visibility: "public"},
	}}, states: states, accepted: true}
}

func TestApplyWaitsForAcceptedDependabotAlertRestore(t *testing.T) {
	service := newAsyncAlertsService(false, true)
	engine, _ := New(service)
	err := engine.applyRemainingSecurity(context.Background(), githubapi.Repository{Owner: "octo", Name: "demo"}, &config.SecurityConfig{
		DependabotAlerts:          &config.FeatureSetting{Enabled: true},
		DependabotSecurityUpdates: &config.FeatureSetting{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if service.reads != 2 {
		t.Fatalf("status reads = %d, want 2", service.reads)
	}
	if got := service.mutations; slices.Index(got, "dependabot-alert-status") > slices.Index(got, "dependabot-security-updates") {
		t.Fatalf("security updates ran before restoration was confirmed: %v", got)
	}
}

func TestApplyAcceptedDependabotRestoreWithoutDependentUpdateDoesNotPoll(t *testing.T) {
	service := newAsyncAlertsService()
	engine, _ := New(service)
	err := engine.applyRemainingSecurity(context.Background(), githubapi.Repository{Owner: "octo", Name: "demo"}, &config.SecurityConfig{
		DependabotAlerts: &config.FeatureSetting{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if service.reads != 0 {
		t.Fatalf("status reads = %d, want no polling without dependent updates", service.reads)
	}
}

func TestApplySynchronousDependabotAlertEnablementDoesNotPoll(t *testing.T) {
	service := newAsyncAlertsService()
	service.accepted = false
	engine, _ := New(service)
	err := engine.applyRemainingSecurity(context.Background(), githubapi.Repository{Owner: "octo", Name: "demo"}, &config.SecurityConfig{
		DependabotAlerts:          &config.FeatureSetting{Enabled: true},
		DependabotSecurityUpdates: &config.FeatureSetting{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if service.reads != 0 {
		t.Fatalf("status reads = %d, want no polling after synchronous success", service.reads)
	}
}

func TestApplyAcceptedDependabotRestoreTimeoutWithOptionalUpdatesDoesNotFail(t *testing.T) {
	service := newAsyncAlertsService()
	engine, _ := New(service)
	engine.alertPollDelay = time.Millisecond
	err := engine.applyRemainingSecurity(context.Background(), githubapi.Repository{Owner: "octo", Name: "demo"}, &config.SecurityConfig{
		DependabotAlerts:          &config.FeatureSetting{Enabled: true},
		DependabotSecurityUpdates: &config.FeatureSetting{Enabled: true, Optional: true},
	})
	if err != nil {
		t.Fatalf("accepted alert restore failed apply: %v", err)
	}
	if slices.Contains(service.mutations, "dependabot-security-updates") {
		t.Fatalf("security updates ran unconfirmed: %v", service.mutations)
	}
}

func TestApplyAcceptedDependabotRestoreReadErrorIsNotSwallowed(t *testing.T) {
	service := newAsyncAlertsService()
	service.readErr = errors.New("status unavailable")
	engine, _ := New(service)
	err := engine.applyRemainingSecurity(context.Background(), githubapi.Repository{Owner: "octo", Name: "demo"}, &config.SecurityConfig{
		DependabotAlerts:          &config.FeatureSetting{Enabled: true},
		DependabotSecurityUpdates: &config.FeatureSetting{Enabled: true, Optional: true},
	})
	if !errors.Is(err, service.readErr) {
		t.Fatalf("error = %v, want the status read error", err)
	}
}

func TestApplyAcceptedDependabotRestoreReadErrorIsReportedByRequiredUpdates(t *testing.T) {
	service := newAsyncAlertsService()
	service.readErr = errors.New("status unavailable")
	engine, _ := New(service)
	err := engine.applyRemainingSecurity(context.Background(), githubapi.Repository{Owner: "octo", Name: "demo"}, &config.SecurityConfig{
		DependabotAlerts:          &config.FeatureSetting{Enabled: true, Optional: true},
		DependabotSecurityUpdates: &config.FeatureSetting{Enabled: true},
	})
	if !errors.Is(err, service.readErr) {
		t.Fatalf("error = %v, want the status read error", err)
	}
}

func TestApplyAcceptedDependabotRestoreTimeoutRespectsOptionalAndBlocksDependentWrite(t *testing.T) {
	for _, optional := range []bool{false, true} {
		t.Run(map[bool]string{false: "required", true: "optional"}[optional], func(t *testing.T) {
			service := newAsyncAlertsService()
			engine, _ := New(service)
			engine.alertPollDelay = time.Millisecond
			err := engine.applyRemainingSecurity(context.Background(), githubapi.Repository{Owner: "octo", Name: "demo"}, &config.SecurityConfig{
				DependabotAlerts:          &config.FeatureSetting{Enabled: true, Optional: optional},
				DependabotSecurityUpdates: &config.FeatureSetting{Enabled: true, Optional: optional},
			})
			if !optional && err == nil {
				t.Fatal("expected required restoration timeout")
			}
			if optional && err != nil {
				t.Fatalf("optional restoration timeout returned error: %v", err)
			}
			if service.reads != 8 || slices.Contains(service.mutations, "dependabot-security-updates") {
				t.Fatalf("reads=%d mutations=%v", service.reads, service.mutations)
			}
		})
	}
}

func TestApplyAcceptedDependabotRestoreCancellationCannotBeSwallowed(t *testing.T) {
	service := newAsyncAlertsService(false)
	engine, _ := New(service)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := engine.applyRemainingSecurity(ctx, githubapi.Repository{Owner: "octo", Name: "demo"}, &config.SecurityConfig{
		DependabotAlerts:          &config.FeatureSetting{Enabled: true, Optional: true},
		DependabotSecurityUpdates: &config.FeatureSetting{Enabled: true, Optional: true},
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want cancellation", err)
	}
	if slices.Contains(service.mutations, "dependabot-security-updates") {
		t.Fatalf("security update mutation despite cancellation: %v", service.mutations)
	}
}
