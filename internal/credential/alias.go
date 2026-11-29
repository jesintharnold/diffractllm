package credential

import (
	"fmt"
	"strings"

	"diffractllm/internal/core/kinds"
)

type Alias struct {
	ModelID          string                `json:"deploymentID,omitempty"`
	ModelName        string                `json:"model_name,omitempty"`
	EndpointProtocol EndpointProtocol      `json:"endpoint_protocol,omitempty"`
	RouteStyle       OpenAIAzureRouteStyle `json:"route_style,omitempty"`
	APIVersion       string                `json:"api_version,omitempty"`
}

var protocolNameHints = []struct {
	Protocol EndpointProtocol
	Match    string
}{
	{ProtocolAnthropic, "claude"},
	{ProtocolAnthropic, "anthropic."},
}

func (a *Alias) Protocol(requested string) EndpointProtocol {
	if a == nil {
		return ProtocolOpenAI
	}
	if a.EndpointProtocol != "" {
		return a.EndpointProtocol
	}
	for _, candidate := range []string{a.ModelName, a.ModelID, requested} {
		if candidate == "" {
			continue
		}
		lowered := strings.ToLower(candidate)
		for _, hint := range protocolNameHints {
			if strings.Contains(lowered, hint.Match) {
				return hint.Protocol
			}
		}
	}
	return ProtocolOpenAI
}

func (a *Alias) Validate() error {
	if a.ModelID == "" {
		return fmt.Errorf("deploymentID is required")
	}

	switch a.EndpointProtocol {
	case "", ProtocolOpenAI, ProtocolAnthropic:
	default:
		return fmt.Errorf("unknown endpoint_protocol %q", a.EndpointProtocol)
	}

	switch a.RouteStyle {
	case "", AzureRouteV1:
	case AzureRouteDeployment:
		if a.EndpointProtocol == ProtocolAnthropic {
			return fmt.Errorf("route_style applies to openai models only")
		}
		if a.APIVersion == "" {
			return fmt.Errorf("api-version is required for deployment route style")
		}
	default:
		return fmt.Errorf("unknown route_style %q", a.RouteStyle)
	}

	return nil
}

type EndpointProtocol kinds.Provider

const (
	ProtocolOpenAI    EndpointProtocol = EndpointProtocol(kinds.ProviderOpenAI)
	ProtocolAnthropic EndpointProtocol = EndpointProtocol(kinds.ProviderAnthropic)
)
