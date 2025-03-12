package lambda

import (
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/lambdafunction"

	"harbinger/internal/models"
	"harbinger/internal/providers/cdktf/common"
)

// FunctionModule provides Lambda function functionality
type FunctionModule struct {
	// Base implementation
}

// New creates a new Lambda function module
func New() *FunctionModule {
	return &FunctionModule{}
}

// Name returns the module name
func (m *FunctionModule) Name() string {
	return "aws.lambda.Function"
}

// Description returns the module description
func (m *FunctionModule) Description() string {
	return "Creates an AWS Lambda function for serverless execution"
}

// DefaultParameters returns the default parameter values
func (m *FunctionModule) DefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"runtime":     "nodejs14.x",
		"handler":     "index.handler",
		"timeout":     30,
		"memory_size": 128,
	}
}

// RequiredParameters returns the required parameters
func (m *FunctionModule) RequiredParameters() []string {
	return []string{"name"}
}

// Examples returns example annotations
func (m *FunctionModule) Examples() []string {
	return []string{
		"// @infra:resource lambda api-handler",
		"// @infra:param name=\"api-processor\"",
		"// @infra:param runtime=\"nodejs14.x\"",
		"// @infra:param memory_size=256",
		"// @infra:param timeout=60",
	}
}

// ValidateParameters validates the provided parameters
func (m *FunctionModule) ValidateParameters(params map[string]interface{}) []string {
	var errors []string

	// Check required parameters
	if _, ok := params["name"]; !ok {
		errors = append(errors, "parameter 'name' is required for Lambda functions")
	}

	// Validate timeout
	if timeout, ok := params["timeout"].(float64); ok {
		if timeout < 1 || timeout > 900 {
			errors = append(errors, "timeout must be between 1 and 900 seconds")
		}
	}

	// Validate memory size
	if memorySize, ok := params["memory_size"].(float64); ok {
		if memorySize < 128 || memorySize > 10240 {
			errors = append(errors, "memory_size must be between 128 and 10240 MB")
		}
		// Check that it's a multiple of 64
		if int(memorySize)%64 != 0 {
			errors = append(errors, "memory_size must be a multiple of 64 MB")
		}
	}

	return errors
}

// GenerateCDKTF creates a Lambda function with CDKTF
func (m *FunctionModule) GenerateCDKTF(scope constructs.Construct, id string, component models.ResourceComponent) constructs.Construct {
	// Extract parameters with defaults
	params := m.DefaultParameters()
	for k, v := range component.Parameters {
		params[k] = v
	}

	// Extract properties
	functionName, _ := params["name"].(string)
	runtime, _ := params["runtime"].(string)
	handler, _ := params["handler"].(string)
	timeout, _ := params["timeout"].(float64)
	memorySize, _ := params["memory_size"].(float64)

	// Create function config
	functionConfig := &lambdafunction.LambdaFunctionConfig{
		FunctionName: common.StringValue(functionName),
		Runtime:      common.StringValue(runtime),
		Handler:      common.StringValue(handler),
		Timeout:      common.NumberValue(timeout),
		MemorySize:   common.NumberValue(memorySize),
	}

	// Handle source code
	sourceCode, _ := params["source_code"].(string)
	if sourceCode == "" {
		// Default inline code for demo purposes
		sourceCode = "exports.handler = async (event) => { return { statusCode: 200, body: 'Hello from Lambda!' }; };"
	}

	functionConfig.SourceCodeHash = common.StringValue(sourceCode)

	// Extract tags
	tags := make(map[string]*string)
	tags["ManagedBy"] = common.StringValue("harbinger")

	// Add any custom tags
	if tagsMap, ok := params["tags"].(map[string]interface{}); ok {
		for k, v := range tagsMap {
			if strVal, ok := v.(string); ok {
				tags[k] = common.StringValue(strVal)
			}
		}
	}

	functionConfig.Tags = &tags

	// Create the function
	function := lambdafunction.NewLambdaFunction(scope, common.StringValue(id), functionConfig)

	return function
}
