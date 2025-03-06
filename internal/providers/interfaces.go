package providers

import (
	"fmt"
	"sync"

	"harbinger/internal/models"
)

// ValidationError represents an error validating a component
type ValidationError struct {
	Component *models.ResourceComponent
	Message   string
	Field     string
}

func (e ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error in %s (%s): %s: %s",
			e.Component.Name, e.Component.Type, e.Field, e.Message)
	}
	return fmt.Sprintf("validation error in %s (%s): %s",
		e.Component.Name, e.Component.Type, e.Message)
}

// Provider defines the interface that all infrastructure providers must implement
type Provider interface {
	// Initialize sets up the provider with configuration
	Initialize(config map[string]interface{}) error

	// Name returns the provider's name
	Name() string

	// ValidateComponents checks if the components are valid for this provider
	ValidateComponents(components []models.ResourceComponent) ([]ValidationError, bool)

	// GenerateManifests creates the infrastructure manifests
	GenerateManifests(components []models.ResourceComponent, options models.GenerateOptions) error

	// GetResourceTypes returns the list of supported resource types
	GetResourceTypes() []string

	// GetResourceSchema returns the schema for a particular resource type
	GetResourceSchema(resourceType string) (map[string]interface{}, error)
}

// ProviderRegistry manages provider registration and lookup
type ProviderRegistry interface {
	// Register adds a provider to the registry
	Register(name string, provider Provider)

	// Get retrieves a provider by name
	Get(name string) (Provider, error)

	// List returns all registered provider names
	List() []string
}

// DefaultRegistry is the default implementation of ProviderRegistry
type DefaultRegistry struct {
	providers map[string]Provider
	mu        sync.RWMutex
}

// NewRegistry creates a new provider registry
func NewRegistry() ProviderRegistry {
	return &DefaultRegistry{
		providers: make(map[string]Provider),
	}
}

// Register adds a provider to the registry
func (r *DefaultRegistry) Register(name string, provider Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[name] = provider
}

// Get retrieves a provider by name
func (r *DefaultRegistry) Get(name string) (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	provider, exists := r.providers[name]
	if !exists {
		return nil, fmt.Errorf("provider '%s' is not registered", name)
	}

	return provider, nil
}

// List returns all registered provider names
func (r *DefaultRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}

	return names
}

// DefaultProviderRegistry is the global provider registry instance
var DefaultProviderRegistry ProviderRegistry = NewRegistry()

// RegisterProvider is a convenience function to register a provider with the default registry
func RegisterProvider(name string, provider Provider) {
	DefaultProviderRegistry.Register(name, provider)
}

// GetProvider is a convenience function to get a provider from the default registry
func GetProvider(name string) (Provider, error) {
	return DefaultProviderRegistry.Get(name)
}

// ListProviders is a convenience function to list providers in the default registry
func ListProviders() []string {
	return DefaultProviderRegistry.List()
}
