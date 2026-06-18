package backstage

// BackstageManifest represents a single YAML document from a Backstage
// catalog-info.yaml file. Only the fields Harbinger cares about are modeled;
// unrecognized fields are ignored by the YAML decoder.
type BackstageManifest struct {
	APIVersion string   `yaml:"apiVersion"`
	Kind       string   `yaml:"kind"`
	Metadata   Metadata `yaml:"metadata"`
	Spec       Spec     `yaml:"spec"`
}

// Metadata holds the entity's name and harbinger.io/* annotations.
type Metadata struct {
	Name        string            `yaml:"name"`
	Annotations map[string]string `yaml:"annotations"`
}

// Spec holds the entity's catalog type and owner.
type Spec struct {
	Type  string `yaml:"type"`
	Owner string `yaml:"owner"`
}
