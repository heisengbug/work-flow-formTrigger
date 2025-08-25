package form_trigger

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"mime"
	"mime/multipart"
	"regexp"
	"strconv"
	"strings"

	"github.com/sugerio/workflow-service-trial/service/workflow_service/core"
	"github.com/sugerio/workflow-service-trial/shared/structs"
	"github.com/valyala/fasthttp"
)

const (
	// Category is the category of FormTrigger.
	Category = structs.CategoryTrigger

	// Name is the name of FormTrigger.
	Name = "n8n-nodes-base.formTrigger"
)

var (
	//go:embed node.json
	rawJson []byte

	//go:embed form.svg
	icon []byte

	//go:embed form.html
	formTemplate string

	// 预编译模板，避免每次动态解析
	formTmpl = template.Must(template.New("form").Parse(formTemplate))
)

type FormTrigger struct {
	spec *structs.WorkflowNodeSpec
}

// FormField represents a single form field configuration
type FormField struct {
	FieldLabel    string            `json:"fieldLabel"`
	FieldType     string            `json:"fieldType"`
	RequiredField bool              `json:"requiredField"`
	FieldOptions  *FormFieldOptions `json:"fieldOptions,omitempty"`
	Multiselect   bool              `json:"multiselect,omitempty"`
}

// FormFieldOptions represents the options for dropdown fields
type FormFieldOptions struct {
	Values []FormFieldOption `json:"values"`
}

// FormFieldOption represents a single option in dropdown
type FormFieldOption struct {
	Option string `json:"option"`
}

// FormConfig represents the complete form configuration
type FormConfig struct {
	FormTitle       string      `json:"formTitle"`
	FormDescription string      `json:"formDescription"`
	FormFields      FormFields  `json:"formFields"`
	ResponseMode    string      `json:"responseMode"`
	Options         interface{} `json:"options"`
}

// FormFields represents the form fields collection
type FormFields struct {
	Values []FormField `json:"values"`
}

func init() {
	ft := &FormTrigger{
		spec: &structs.WorkflowNodeSpec{},
	}
	ft.spec.JsonConfig = rawJson
	ft.spec.GenerateSpec()
	core.Register(ft)
	core.RegisterEmbedIcons(Name, icon)
}

func (ft *FormTrigger) Category() structs.NodeObjectCategory {
	return Category
}

func (ft *FormTrigger) Name() string {
	return Name
}

func (ft *FormTrigger) DefaultSpec() interface{} {
	return ft.spec
}

func (ft *FormTrigger) Execute(ctx context.Context, input *structs.NodeExecuteInput) *structs.NodeExecutionResult {
	// For trigger nodes, the Execute method is called when the workflow is triggered
	// The actual form handling logic will be in the webhook handler

	// Extract form data from the HTTP request
	request := input.AdditionalData.HttpRequest
	if request == nil {
		return core.GenerateFailedResponse("FormTrigger", fmt.Errorf("no HTTP request data available"))
	}

	// Parse form data and create return item (validation already done in webhook layer)
	returnItem, err := ft.generateFormOutput(request, input.Params)
	if err != nil {
		return core.GenerateFailedResponse("FormTrigger", fmt.Errorf("failed to process form data: %v", err))
	}

	return core.GenerateSuccessResponse(structs.NodeData{
		{
			"json": returnItem,
		},
	}, []structs.NodeData{})
}

// GenerateFormHTML generates the HTML form based on node configuration
func (ft *FormTrigger) GenerateFormHTML(node *structs.WorkflowNode) (string, error) {
	// Parse form configuration from node parameters
	config, err := ft.parseFormConfig(node)
	if err != nil {
		return "", fmt.Errorf("failed to parse form config: %v", err)
	}

	// Execute template with configuration using pre-compiled template
	var buf strings.Builder
	err = formTmpl.Execute(&buf, config)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %v", err)
	}

	return buf.String(), nil
}

// parseFormConfig extracts form configuration from node parameters
func (ft *FormTrigger) parseFormConfig(node *structs.WorkflowNode) (*FormConfig, error) {
	config := &FormConfig{}

	// Extract basic form information
	if title, ok := node.Parameters["formTitle"].(string); ok {
		config.FormTitle = title
	}

	if desc, ok := node.Parameters["formDescription"].(string); ok {
		config.FormDescription = desc
	}

	if respMode, ok := node.Parameters["responseMode"].(string); ok {
		config.ResponseMode = respMode
	} else {
		config.ResponseMode = "onReceived"
	}

	// Extract form fields
	if fieldsRaw, ok := node.Parameters["formFields"]; ok {
		fieldsData, err := json.Marshal(fieldsRaw)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal form fields: %v", err)
		}

		err = json.Unmarshal(fieldsData, &config.FormFields)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal form fields: %v", err)
		}
	}

	// Extract options
	if options, ok := node.Parameters["options"]; ok {
		config.Options = options
	}

	return config, nil
}

// ParseFormData parses form submission data from HTTP request
func (ft *FormTrigger) ParseFormData(request *fasthttp.Request) (map[string]interface{}, error) {
	formData := make(map[string]interface{})

	// Check Content-Type to determine parsing method
	contentType := string(request.Header.ContentType())

	if strings.Contains(contentType, "multipart/form-data") {
		// Use standard library to parse multipart/form-data
		mediaType, params, err := mime.ParseMediaType(contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to parse Content-Type: %v", err)
		}

		if !strings.HasPrefix(mediaType, "multipart/") {
			return nil, fmt.Errorf("not a multipart Content-Type")
		}

		boundary, ok := params["boundary"]
		if !ok {
			return nil, fmt.Errorf("no boundary parameter found")
		}

		// Create multipart reader
		reader := multipart.NewReader(bytes.NewReader(request.Body()), boundary)

		// Read all form fields
		for {
			part, err := reader.NextPart()
			if err != nil {
				break // End of multipart data
			}

			fieldName := part.FormName()
			if fieldName == "" {
				part.Close()
				continue
			}

			// Read field value
			buf := new(bytes.Buffer)
			buf.ReadFrom(part)
			fieldValue := buf.String()
			part.Close()

			// Handle multiple values for the same key
			if existing, exists := formData[fieldName]; exists {
				switch v := existing.(type) {
				case []string:
					formData[fieldName] = append(v, fieldValue)
				case string:
					formData[fieldName] = []string{v, fieldValue}
				}
			} else {
				formData[fieldName] = fieldValue
			}
		}
	} else {
		// Parse application/x-www-form-urlencoded data
		request.PostArgs().VisitAll(func(key, value []byte) {
			keyStr := string(key)
			valueStr := string(value)

			// Handle multiple values for the same key (e.g., multi-select)
			if existing, exists := formData[keyStr]; exists {
				// Convert to slice if not already
				switch v := existing.(type) {
				case []string:
					formData[keyStr] = append(v, valueStr)
				case string:
					formData[keyStr] = []string{v, valueStr}
				}
			} else {
				formData[keyStr] = valueStr
			}
		})
	}

	return formData, nil
}

// ValidateFormData validates form data from HTTP request (implements FormDataValidator interface)
func (ft *FormTrigger) ValidateFormData(node *structs.WorkflowNode, request *fasthttp.Request) error {
	// Parse form data from request
	formData, err := ft.ParseFormData(request)
	if err != nil {
		return fmt.Errorf("failed to parse form data: %v", err)
	}

	// Call the internal validation method
	return ft.validateFormDataInternal(node, formData)
}

// validateFormDataInternal validates form data against field requirements (internal method)
func (ft *FormTrigger) validateFormDataInternal(node *structs.WorkflowNode, formData map[string]interface{}) error {
	config, err := ft.parseFormConfig(node)
	if err != nil {
		return fmt.Errorf("failed to parse form config for validation: %v", err)
	}

	// Validate required fields
	for _, field := range config.FormFields.Values {
		if field.RequiredField {
			value, exists := formData[field.FieldLabel]
			if !exists || value == "" {
				return fmt.Errorf("required field '%s' is missing or empty", field.FieldLabel)
			}
		}

		// Type-specific validation
		if value, exists := formData[field.FieldLabel]; exists && value != "" {
			if err := ft.validateFieldValue(field, value); err != nil {
				return fmt.Errorf("validation failed for field '%s': %v", field.FieldLabel, err)
			}
		}
	}

	return nil
}

// validateFieldValue validates a single field value based on its type
func (ft *FormTrigger) validateFieldValue(field FormField, value interface{}) error {
	switch field.FieldType {
	case "number":
		if str, ok := value.(string); ok {
			if _, err := strconv.ParseFloat(str, 64); err != nil {
				return fmt.Errorf("invalid number format")
			}
		}
	case "email":
		if str, ok := value.(string); ok {
			if err := ft.validateEmailFormat(str); err != nil {
				return err
			}
		}
	case "dropdown":
		// Validate that the value is among the allowed options
		if field.FieldOptions != nil {
			return ft.validateDropdownValue(field.FieldOptions.Values, value)
		}
	}

	return nil
}

// validateEmailFormat validates email address format using a simple regex pattern
func (ft *FormTrigger) validateEmailFormat(email string) error {
	// 使用简单但实用的email正则表达式验证
	// 这个正则表达式覆盖了大部分常见的email格式
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	if !emailRegex.MatchString(email) {
		return fmt.Errorf("invalid email format")
	}

	return nil
}

// validateDropdownValue validates dropdown values, supporting both single and multi-select
func (ft *FormTrigger) validateDropdownValue(options []FormFieldOption, value interface{}) error {
	// Helper function to check if a single value is valid
	isValidOption := func(val string) bool {
		for _, option := range options {
			if option.Option == val {
				return true
			}
		}
		return false
	}

	switch v := value.(type) {
	case string:
		// Single selection
		if !isValidOption(v) {
			return fmt.Errorf("invalid option selected: %s", v)
		}
	case []string:
		// Multi-selection
		for _, val := range v {
			if !isValidOption(val) {
				return fmt.Errorf("invalid option selected: %s", val)
			}
		}
	default:
		// Convert to string as fallback
		valueStr := fmt.Sprintf("%v", value)
		if !isValidOption(valueStr) {
			return fmt.Errorf("invalid option selected: %s", valueStr)
		}
	}

	return nil
}

// generateFormOutput creates the output data structure from form submission
// This method is used by the webhook layer validation
func (ft *FormTrigger) generateFormOutput(request *fasthttp.Request, node *structs.WorkflowNode) (map[string]interface{}, error) {
	// Parse form data
	formData, err := ft.ParseFormData(request)
	if err != nil {
		return nil, fmt.Errorf("failed to parse form data: %v", err)
	}

	return ft.buildFormOutput(request, formData), nil
}

// buildFormOutput builds the final output structure
func (ft *FormTrigger) buildFormOutput(request *fasthttp.Request, formData map[string]interface{}) map[string]interface{} {
	// Parse headers
	headers := make(map[string]string)
	request.Header.VisitAll(func(key, value []byte) {
		headers[string(key)] = string(value)
	})

	// Parse query parameters
	query := make(map[string]string)
	request.URI().QueryArgs().VisitAll(func(key, value []byte) {
		query[string(key)] = string(value)
	})

	return map[string]interface{}{
		"formData": formData,
		"headers":  headers,
		"query":    query,
		"body":     string(request.Body()),
	}
}
