package nodes_test

// Command to run this test only
// go test -v service/workflow_service/nodes_test/init_test.go service/workflow_service/nodes_test/form_trigger_test.go

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/sugerio/workflow-service-trial/service/workflow_service/api"
	"github.com/sugerio/workflow-service-trial/service/workflow_service/core"
	"github.com/sugerio/workflow-service-trial/service/workflow_service/nodes/form_trigger"
	"github.com/sugerio/workflow-service-trial/shared/structs"
)

type FormTriggerTestSuite struct {
	suite.Suite
}

func Test_FormTrigger(t *testing.T) {
	suite.Run(t, new(FormTriggerTestSuite))
}

func (s *FormTriggerTestSuite) Test() {
	s.T().Run("TestFormTriggerSpec", func(t *testing.T) {
		t.Parallel()
		assert := require.New(s.T())

		var nodeSpec structs.WorkflowNodeDescriptionSpec
		testFile, err := os.ReadFile("../nodes/form_trigger/node.json")
		assert.Nil(err)
		err = json.Unmarshal(testFile, &nodeSpec)
		assert.Nil(err)

		assert.Equal("Waiting for you to submit the form", nodeSpec.EventTriggerDescription)
		assert.Equal("n8n Form Trigger", nodeSpec.DisplayName)
		assert.Equal(2, len(nodeSpec.Webhooks))

		// Check GET webhook
		getWebhook := nodeSpec.Webhooks[0]
		assert.Equal("GET", getWebhook.HttpMethod)
		assert.True(getWebhook.IsForm)

		// Check POST webhook
		postWebhook := nodeSpec.Webhooks[1]
		assert.Equal("POST", postWebhook.HttpMethod)
		assert.True(postWebhook.IsForm)
	})

	s.T().Run("TestFormTriggerNodeCreation", func(t *testing.T) {
		t.Parallel()
		assert := require.New(s.T())

		executor := core.NewExecutor(form_trigger.Name)
		node := executor.GetNode()
		assert.Equal("n8n Form Trigger", node.DefaultSpec().(*structs.WorkflowNodeSpec).NodeSpec.DisplayName)
		assert.Equal("n8n-nodes-base.formTrigger", node.Name())
		assert.Equal(structs.NodeObjectCategory(structs.CategoryTrigger), node.Category())
	})

	s.T().Run("TestFormTriggerGETRequest", func(t *testing.T) {
		t.Parallel()
		assert := require.New(s.T())

		// Create Organization for test
		organization := structs.CreateOrganization_Testing(rdsDbQueries, sid, "")

		// Create Workflow for test
		newWorkflow, err := api.CreateWorkflow_Testing(
			testFiberLambda, organization.ID, "../api/test_files/form_trigger_simple_workflow.json")
		assert.Nil(err)
		workflowID := newWorkflow.ID

		// Active the workflow
		err = api.ActivateWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)

		nodeId, webhookId, err := api.GetWebhookIdAndNodeIdInWorkflow(newWorkflow)
		assert.Nil(err)

		// Call GET request to get form HTML
		response, err := api.CallWebhookFullResponse_Testing(
			testFiberLambda, http.MethodGet, workflowID, nodeId, webhookId, false, "")
		assert.Nil(err)
		assert.Equal(200, response.StatusCode)

		// Verify HTML content
		htmlBody := response.Body
		assert.Contains(htmlBody, "<title>Contact Form</title>")
		assert.Contains(htmlBody, "Please fill out this form to contact us")
		assert.Contains(htmlBody, "Name")
		assert.Contains(htmlBody, "Email")
		assert.Contains(htmlBody, "Message")
		assert.Contains(htmlBody, `name="Name"`)
		assert.Contains(htmlBody, `name="Email"`)
		assert.Contains(htmlBody, `name="Message"`)
		assert.Contains(htmlBody, "required")

		// Verify content type (check MultiValueHeaders first, then Headers)
		contentType := response.Headers["Content-Type"]
		if contentType == "" && len(response.MultiValueHeaders["Content-Type"]) > 0 {
			contentType = response.MultiValueHeaders["Content-Type"][0]
		}
		assert.Equal("text/html; charset=utf-8", contentType)

		// Delete workflow
		err = api.DeleteWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)
	})

	s.T().Run("TestFormTriggerComplexGETRequest", func(t *testing.T) {
		t.Parallel()
		assert := require.New(s.T())

		// Create Organization for test
		organization := structs.CreateOrganization_Testing(rdsDbQueries, sid, "")

		// Create Workflow for test
		newWorkflow, err := api.CreateWorkflow_Testing(
			testFiberLambda, organization.ID, "../api/test_files/form_trigger_complex_workflow.json")
		assert.Nil(err)
		workflowID := newWorkflow.ID

		// Active the workflow
		err = api.ActivateWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)

		nodeId, webhookId, err := api.GetWebhookIdAndNodeIdInWorkflow(newWorkflow)
		assert.Nil(err)

		// Call GET request to get form HTML
		response, err := api.CallWebhookFullResponse_Testing(
			testFiberLambda, http.MethodGet, workflowID, nodeId, webhookId, false, "")
		assert.Nil(err)
		assert.Equal(200, response.StatusCode)

		// Verify HTML content for complex form
		htmlBody := response.Body
		assert.Contains(htmlBody, "<title>Registration Form</title>")
		assert.Contains(htmlBody, "Complete this registration form")

		// Check all field types
		assert.Contains(htmlBody, `type="text"`)     // Full Name, Email
		assert.Contains(htmlBody, `type="number"`)   // Age
		assert.Contains(htmlBody, `type="date"`)     // Birth Date
		assert.Contains(htmlBody, `type="password"`) // Password
		assert.Contains(htmlBody, `<select`)         // Dropdowns
		assert.Contains(htmlBody, `<textarea`)       // Comments

		// Check dropdown options
		assert.Contains(htmlBody, "United States")
		assert.Contains(htmlBody, "Canada")
		assert.Contains(htmlBody, "Technology")
		assert.Contains(htmlBody, "Sports")

		// Check multiselect
		assert.Contains(htmlBody, `multiple`)

		// Delete workflow
		err = api.DeleteWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)
	})

	s.T().Run("TestFormTriggerPOSTRequest", func(t *testing.T) {
		t.Parallel()
		assert := require.New(s.T())

		// Create Organization for test
		organization := structs.CreateOrganization_Testing(rdsDbQueries, sid, "")

		// Create Workflow for test
		newWorkflow, err := api.CreateWorkflow_Testing(
			testFiberLambda, organization.ID, "../api/test_files/form_trigger_simple_workflow.json")
		assert.Nil(err)
		workflowID := newWorkflow.ID

		// Active the workflow
		err = api.ActivateWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)

		nodeId, webhookId, err := api.GetWebhookIdAndNodeIdInWorkflow(newWorkflow)
		assert.Nil(err)

		// Prepare form data
		formData := "Name=John+Doe&Email=john%40example.com&Message=Hello+World"

		// Call POST request to submit form with correct content type
		response, err := api.CallWebhookFullResponseWithContentType_Testing(
			testFiberLambda, http.MethodPost, workflowID, nodeId, webhookId, false, formData, "application/x-www-form-urlencoded")
		assert.Nil(err)
		assert.Equal(200, response.StatusCode)

		// Verify response contains execution info
		var responseBody map[string]interface{}
		err = json.Unmarshal([]byte(response.Body), &responseBody)
		assert.Nil(err)
		assert.Equal("Workflow was started", responseBody["message"].(string))
		executionId := responseBody["executionId"].(string)
		assert.NotEmpty(executionId)

		// Wait a bit for execution to complete
		time.Sleep(2 * time.Second)

		// Get and verify execution result
		execution, err := api.GetWorkflowExecution_Testing(testFiberLambda, organization.ID, executionId)
		assert.Nil(err)
		assert.NotNil(execution)
		assert.Equal(structs.WorkflowExecutionStatus_Success, execution.Status)

		// Delete workflow
		err = api.DeleteWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)
	})

	s.T().Run("TestFormTriggerPOSTComplexForm", func(t *testing.T) {
		t.Parallel()
		assert := require.New(s.T())

		// Create Organization for test
		organization := structs.CreateOrganization_Testing(rdsDbQueries, sid, "")

		// Create Workflow for test
		newWorkflow, err := api.CreateWorkflow_Testing(
			testFiberLambda, organization.ID, "../api/test_files/form_trigger_complex_workflow.json")
		assert.Nil(err)
		workflowID := newWorkflow.ID

		// Active the workflow
		err = api.ActivateWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)

		nodeId, webhookId, err := api.GetWebhookIdAndNodeIdInWorkflow(newWorkflow)
		assert.Nil(err)

		// Prepare complex form data with all field types
		formData := strings.Join([]string{
			"Full+Name=Jane+Smith",
			"Email+Address=jane%40example.com",
			"Age=25",
			"Birth+Date=1998-05-15",
			"Password=secret123",
			"Country=Canada",
			"Interests=Technology",
			"Interests=Travel", // Multiple selection
			"Comments=This+is+a+test+registration",
		}, "&")

		// Call POST request to submit complex form with correct content type
		response, err := api.CallWebhookFullResponseWithContentType_Testing(
			testFiberLambda, http.MethodPost, workflowID, nodeId, webhookId, false, formData, "application/x-www-form-urlencoded")
		assert.Nil(err)

		assert.Equal(200, response.StatusCode)

		// Since responseMode is "lastNode", we should get the processed result directly
		var responseBody map[string]interface{}
		err = json.Unmarshal([]byte(response.Body), &responseBody)
		assert.Nil(err)

		// Verify the processed data structure
		assert.True(responseBody["success"].(bool))
		user := responseBody["user"].(map[string]interface{})
		assert.Equal("Jane Smith", user["name"])
		assert.Equal("jane@example.com", user["email"])
		assert.Equal(float64(25), user["age"]) // JSON unmarshals numbers as float64
		assert.Equal("Canada", user["country"])

		interests := user["interests"].([]interface{})
		assert.Contains(interests, "Technology")
		assert.Contains(interests, "Travel")

		// Delete workflow
		err = api.DeleteWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)
	})

	s.T().Run("TestFormTriggerInvalidMethod", func(t *testing.T) {
		t.Parallel()
		assert := require.New(s.T())

		// Create Organization for test
		organization := structs.CreateOrganization_Testing(rdsDbQueries, sid, "")

		// Create Workflow for test
		newWorkflow, err := api.CreateWorkflow_Testing(
			testFiberLambda, organization.ID, "../api/test_files/form_trigger_simple_workflow.json")
		assert.Nil(err)
		workflowID := newWorkflow.ID

		// Active the workflow
		err = api.ActivateWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)

		nodeId, webhookId, err := api.GetWebhookIdAndNodeIdInWorkflow(newWorkflow)
		assert.Nil(err)

		// Try unsupported HTTP method
		response, err := api.CallWebhookFullResponse_Testing(
			testFiberLambda, http.MethodPut, workflowID, nodeId, webhookId, false, "")
		assert.Nil(err)
		assert.Equal(404, response.StatusCode) // Should return not found (webhook with PUT method doesn't exist)

		// Delete workflow
		err = api.DeleteWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)
	})

	s.T().Run("TestFormTriggerOfficialExample", func(t *testing.T) {
		t.Parallel()
		assert := require.New(s.T())

		// Create Organization for test
		organization := structs.CreateOrganization_Testing(rdsDbQueries, sid, "")

		// Create Workflow using official example configuration
		newWorkflow, err := api.CreateWorkflow_Testing(
			testFiberLambda, organization.ID, "../api/test_files/form_trigger_official_example.json")
		assert.Nil(err)
		workflowID := newWorkflow.ID

		// Active the workflow
		err = api.ActivateWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)

		nodeId, webhookId, err := api.GetWebhookIdAndNodeIdInWorkflow(newWorkflow)
		assert.Nil(err)

		// Test GET request - should return HTML form with email input type
		getResponse, err := api.CallWebhookFullResponse_Testing(
			testFiberLambda, http.MethodGet, workflowID, nodeId, webhookId, false, "")
		assert.Nil(err)
		assert.Equal(200, getResponse.StatusCode)

		// Verify HTML contains email input type
		assert.Contains(getResponse.Body, `<input type="email"`)
		assert.Contains(getResponse.Body, `name="Email"`)
		assert.Contains(getResponse.Body, "Contact Us Now Customize")
		assert.Contains(getResponse.Body, "We&#39;ll get back to you soon") // HTML escaped apostrophe

		// Test POST request with valid email
		validFormData := "Name=John+Doe&Email=john.doe%40example.com&Address=123+Main+St&Hobby=basketball"
		postResponse, err := api.CallWebhookFullResponseWithContentType_Testing(
			testFiberLambda, http.MethodPost, workflowID, nodeId, webhookId, false,
			validFormData, "application/x-www-form-urlencoded")
		assert.Nil(err)
		assert.Equal(200, postResponse.StatusCode)

		// Verify response contains workflow result (lastNode mode returns final result synchronously)
		// The response should contain the processed form data from the Code node
		assert.Contains(postResponse.Body, "formData")
		assert.Contains(postResponse.Body, "myNewField")

		// Test POST request with invalid email format
		invalidFormData := "Name=John+Doe&Email=invalid-email&Address=123+Main+St&Hobby=basketball"
		invalidResponse, err := api.CallWebhookFullResponseWithContentType_Testing(
			testFiberLambda, http.MethodPost, workflowID, nodeId, webhookId, false,
			invalidFormData, "application/x-www-form-urlencoded")
		assert.Nil(err)

		// Should return 500 with validation error
		assert.Equal(500, invalidResponse.StatusCode)
		assert.Contains(invalidResponse.Body, "invalid email format")

		// Test POST request with missing required fields
		missingFieldData := "Name=John+Doe&Address=123+Main+St"
		missingResponse, err := api.CallWebhookFullResponseWithContentType_Testing(
			testFiberLambda, http.MethodPost, workflowID, nodeId, webhookId, false,
			missingFieldData, "application/x-www-form-urlencoded")
		assert.Nil(err)

		// Should return 500 with validation error for missing required field
		assert.Equal(500, missingResponse.StatusCode)
		assert.Contains(missingResponse.Body, "required field")

		// Delete workflow
		err = api.DeleteWorkflow_Testing(testFiberLambda, organization.ID, workflowID)
		assert.Nil(err)
	})
}
