package core

import (
	"fmt"
	"sync"

	"harbinger/internal/models"
	"harbinger/internal/providers/terraform/common"
	"harbinger/internal/providers/terraform/core/dynamodb"
	"harbinger/internal/providers/terraform/core/s3"
)

// Use the Module interface from common package
type Module = common.Module

// ModuleRegistry manages the available core modules
type ModuleRegistry struct {
	modules     map[string]Module
	modulesMu   sync.RWMutex
	typeAliases map[string]string
}

// NewModuleRegistry creates a new module registry with all core modules registered
func NewModuleRegistry() *ModuleRegistry {
	r := &ModuleRegistry{
		modules:     make(map[string]Module),
		typeAliases: make(map[string]string),
	}

	// Register core modules from their respective packages
	r.RegisterModule(s3.New())
	r.RegisterModule(dynamodb.New())

	// Register aliases
	r.RegisterAlias("s3", "aws.s3.Bucket")
	r.RegisterAlias("dynamodb", "aws.dynamodb.Table")

	return r
}

// RegisterModule registers a module
func (r *ModuleRegistry) RegisterModule(module Module) {
	r.modulesMu.Lock()
	defer r.modulesMu.Unlock()

	r.modules[module.Name()] = module
}

// GetModule returns a module by name
func (r *ModuleRegistry) GetModule(name string) (Module, bool) {
	r.modulesMu.RLock()
	defer r.modulesMu.RUnlock()

	// Check if name is an alias
	if alias, ok := r.typeAliases[name]; ok {
		name = alias
	}

	module, ok := r.modules[name]
	return module, ok
}

// RegisterAlias registers a type alias
func (r *ModuleRegistry) RegisterAlias(alias, target string) {
	r.modulesMu.Lock()
	defer r.modulesMu.Unlock()

	r.typeAliases[alias] = target
}

// ListModules returns all registered modules
func (r *ModuleRegistry) ListModules() []Module {
	r.modulesMu.RLock()
	defer r.modulesMu.RUnlock()

	modules := make([]Module, 0, len(r.modules))
	for _, module := range r.modules {
		modules = append(modules, module)
	}

	return modules
}

// ValidateComponent validates a component against its module
func (r *ModuleRegistry) ValidateComponent(component models.ResourceComponent) []string {
	module, ok := r.GetModule(component.Type)
	if !ok {
		return []string{fmt.Sprintf("unknown resource type: %s", component.Type)}
	}

	return module.ValidateParameters(component.Parameters)
}
