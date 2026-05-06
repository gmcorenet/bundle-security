package security

import (
	"context"

	gmcore_bundle "github.com/gmcorenet/sdk/gmcore-bundle"
)

func init() {
}

type Bundle struct {
	gmcore_bundle.BaseBundle
	FirewallRules []FirewallRule
	Voters        []Voter
}

func NewBundle() *Bundle {
	return &Bundle{
		FirewallRules: make([]FirewallRule, 0),
		Voters:        make([]Voter, 0),
	}
}

func (b *Bundle) Name() string { return "security-bundle" }

func (b *Bundle) Boot(ctx context.Context) error {
	return nil
}

func (b *Bundle) Shutdown() error {
	return nil
}

type FirewallRule struct {
	Pattern   string `json:"pattern" yaml:"pattern"`
	Methods   []string `json:"methods" yaml:"methods"`
	Roles     []string `json:"roles" yaml:"roles"`
	Anonymous bool   `json:"anonymous" yaml:"anonymous"`
	Stateless bool   `json:"stateless" yaml:"stateless"`
}

type Voter interface {
	Vote(token interface{}, subject interface{}, attributes []string) (bool, error)
	Supports(subject interface{}, attributes []string) bool
}

type UserProvider interface {
	LoadUserByIdentifier(identifier string) (interface{}, error)
	LoadUserByCredentials(credentials map[string]interface{}) (interface{}, error)
	RefreshUser(user interface{}) (interface{}, error)
	SupportsClass(class string) bool
}
