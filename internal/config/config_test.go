package config

import (
	"testing"

	"github.com/spf13/viper"
)

func TestValidateAcceptsEmptySlackWebhookURL(t *testing.T) {
	cfg := &Config{}

	if err := validate(cfg); err != nil {
		t.Fatalf("expected empty Slack webhook URL to be allowed, got %v", err)
	}
}

func TestValidateAcceptsHTTPSSlackWebhookURL(t *testing.T) {
	cfg := &Config{Alerts: AlertsConfig{SlackWebhookURL: "https://hooks.slack.com/services/T000/B000/XXX"}}

	if err := validate(cfg); err != nil {
		t.Fatalf("expected valid Slack webhook URL, got %v", err)
	}
}

func TestValidateRejectsInvalidSlackWebhookURL(t *testing.T) {
	tests := []string{
		"not-a-url",
		"http://hooks.slack.com/services/T000/B000/XXX",
		"https://",
	}

	for _, slackWebhookURL := range tests {
		t.Run(slackWebhookURL, func(t *testing.T) {
			cfg := &Config{Alerts: AlertsConfig{SlackWebhookURL: slackWebhookURL}}

			if err := validate(cfg); err == nil {
				t.Fatalf("expected %q to be rejected", slackWebhookURL)
			}
		})
	}
}

func TestLoadReadsSlackWebhookURLEnvVar(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	t.Setenv("SLACK_WEBHOOK_URL", "https://hooks.slack.com/services/T000/B000/XXX")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected config to load with Slack webhook URL env var, got %v", err)
	}

	if cfg.Alerts.SlackWebhookURL != "https://hooks.slack.com/services/T000/B000/XXX" {
		t.Fatalf("expected Slack webhook URL from env var, got %q", cfg.Alerts.SlackWebhookURL)
	}
}
