package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"testing"

	"github.com/cli/go-gh/pkg/api"
)

// TestDataPath is the standard location for test fixture data
const TestDataPath = "testdata/metrics.json"

// Helper function to load test metrics from a file
// This function loads GitHub Copilot metrics data from a JSON file
// for use in unit tests. It unmarshals the data into the CopilotMetrics struct.
func loadTestMetricsFromFile(t *testing.T, filePath string) []CopilotMetrics {
	t.Helper() // Mark as a test helper function
	
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read test data file: %v", err)
	}

	var metrics []CopilotMetrics
	err = json.Unmarshal(data, &metrics)
	if err != nil {
		t.Fatalf("Failed to unmarshal test data: %v", err)
	}

	return metrics
}

// mockRESTClient implements the api.RESTClient interface
// It allows us to simulate GitHub API responses in tests without making real network calls
type mockRESTClient struct {
	getResponses map[string]interface{} // Map of endpoint paths to mock responses
}

// newMockRESTClient creates a new mock REST client with the given response map
func newMockRESTClient(responses map[string]interface{}) *mockRESTClient {
	return &mockRESTClient{
		getResponses: responses,
	}
}

// Get implements the api.RESTClient Get method
func (c *mockRESTClient) Get(path string, response interface{}) error {
	if resp, ok := c.getResponses[path]; ok {
		// Convert the mock response to the expected type
		data, err := json.Marshal(resp)
		if err != nil {
			return err
		}
		return json.Unmarshal(data, response)
	}
	return fmt.Errorf("unexpected path: %s", path)
}

// Delete implements the api.RESTClient Delete method
func (c *mockRESTClient) Delete(path string, response interface{}) error {
	return fmt.Errorf("not implemented")
}

// Patch implements the api.RESTClient Patch method
func (c *mockRESTClient) Patch(path string, body io.Reader, response interface{}) error {
	return fmt.Errorf("not implemented")
}

// Post implements the api.RESTClient Post method
func (c *mockRESTClient) Post(path string, body io.Reader, response interface{}) error {
	return fmt.Errorf("not implemented")
}

// Put implements the api.RESTClient Put method
func (c *mockRESTClient) Put(path string, body io.Reader, response interface{}) error {
	return fmt.Errorf("not implemented")
}

// Do implements the api.RESTClient Do method
func (c *mockRESTClient) Do(method, path string, body io.Reader, response interface{}) error {
	if method == http.MethodGet {
		return c.Get(path, response)
	}
	return fmt.Errorf("method %s not implemented in mock", method)
}

// Add the missing DoWithContext method required by the api.RESTClient interface
func (c *mockRESTClient) DoWithContext(ctx context.Context, method, path string, body io.Reader, response interface{}) error {
	// Simply delegate to the non-context version for the mock
	return c.Do(method, path, body, response)
}

// Add the missing Request method required by the api.RESTClient interface
func (c *mockRESTClient) Request(method, path string, body io.Reader) (*http.Response, error) {
	return nil, fmt.Errorf("Request method not implemented in mock")
}

// Add the missing RequestWithContext method required by the api.RESTClient interface
func (c *mockRESTClient) RequestWithContext(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	// Simply delegate to the non-context version for the mock
	return c.Request(method, path, body)
}

// setupMockRESTClientForOrg creates a mock client with responses for a valid organization
func setupMockRESTClientForOrg(t *testing.T, orgName string) *mockRESTClient {
	t.Helper() // Mark as a test helper function
	
	// Load test metrics from file
	metrics := loadTestMetricsFromFile(t, TestDataPath)
	
	// Return a configured mock client
	return newMockRESTClient(map[string]interface{}{
		fmt.Sprintf("orgs/%s/copilot/metrics", orgName): metrics,
		fmt.Sprintf("orgs/%s/copilot/billing/seats", orgName): CopilotBilling{
			Total: 400,
		},
		// Response for the organization check
		fmt.Sprintf("orgs/%s", orgName): map[string]interface{}{
			"login": orgName,
			"id":    12345,
		},
	})
}

// TestGetInsights tests the calculation of insights from metrics data
func TestGetInsights(t *testing.T) {
	// Load test metrics from file
	metrics := loadTestMetricsFromFile(t, TestDataPath)
	
	// Create mock billing data
	mockBilling := CopilotBilling{
		Total: 400, // 400 total seats
	}

	// Call getInsights function with test data
	scopeName := "testorg"
	scopeType := "orgs"
	insight := getInsights(scopeName, scopeType, metrics, mockBilling)

	// Verify the basic structure of the returned insight
	if insight.ScopeName != scopeName {
		t.Errorf("Expected scope name %s, got %s", scopeName, insight.ScopeName)
	}

	if insight.ScopeType != scopeType {
		t.Errorf("Expected scope type %s, got %s", scopeType, insight.ScopeType)
	}

	// Test seat utilization rate calculation
	// With 400 seats and varying engaged users per day, check if the calculation is correct
	totalEngagedUsers := 0
	for _, m := range metrics {
		totalEngagedUsers += m.TotalEngagedUsers
	}
	expectedSeatUtilizationRate := float64(totalEngagedUsers) / float64(len(metrics)) / float64(mockBilling.Total)
	
	if insight.AdoptionUtilization.SeatUtilizationRate.Value != expectedSeatUtilizationRate {
		t.Errorf("Expected seat utilization rate %f, got %f", 
			expectedSeatUtilizationRate, 
			insight.AdoptionUtilization.SeatUtilizationRate.Value)
	}

	// Test active vs engaged users calculation
	totalActiveUsers := 0
	for _, m := range metrics {
		totalActiveUsers += m.TotalActiveUsers
	}
	expectedActiveVsEngagedUsers := float64(totalEngagedUsers) / float64(totalActiveUsers)
	
	if insight.AdoptionUtilization.ActiveVsEngagedUsers.Value != expectedActiveVsEngagedUsers {
		t.Errorf("Expected active vs engaged users %f, got %f", 
			expectedActiveVsEngagedUsers, 
			insight.AdoptionUtilization.ActiveVsEngagedUsers.Value)
	}

	// Test IDE adoption calculation
	if insight.AdoptionUtilization.IDEAdoption.Value <= 0 {
		t.Errorf("Expected IDE adoption to be greater than 0, got %f", 
			insight.AdoptionUtilization.IDEAdoption.Value)
	}

	// Test editor preference calculation
	// VSCode should be one of the popular editors based on the sample data
	if _, exists := insight.StrategicGrowth.EditorPreferenceIndex["vscode"]; !exists {
		t.Errorf("Expected to find vscode in editor preference index")
	}

	// Test feature engagement rates
	if _, exists := insight.AdoptionUtilization.FeatureEngagementRate["ide_chat"]; !exists {
		t.Errorf("Expected to find ide_chat in feature engagement rates")
	}
}

// TestGetInsightsEdgeCases tests edge cases with empty or zero values
func TestGetInsightsEdgeCases(t *testing.T) {
	// Create empty metrics
	emptyMetrics := []CopilotMetrics{}
	
	// Create mock billing with zero seats
	zeroBilling := CopilotBilling{
		Total: 0,
	}

	// Call getInsights with empty data
	insight := getInsights("testempty", "orgs", emptyMetrics, zeroBilling)

	// We should still get a valid insight object
	if insight.ScopeName != "testempty" {
		t.Errorf("Expected scope name testempty, got %s", insight.ScopeName)
	}

	// Verify that metrics without any data don't cause division by zero errors
	if !isFiniteFloat(insight.AdoptionUtilization.SeatUtilizationRate.Value) {
		t.Errorf("Seat utilization rate should be a finite value, got %f", 
			insight.AdoptionUtilization.SeatUtilizationRate.Value)
	}

	if !isFiniteFloat(insight.AdoptionUtilization.ActiveVsEngagedUsers.Value) {
		t.Errorf("Active vs engaged users should be a finite value, got %f", 
			insight.AdoptionUtilization.ActiveVsEngagedUsers.Value)
	}
}

// Helper function to check if a float is finite (not NaN or Inf)
func isFiniteFloat(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// TestFetchCopilotUsage tests the FetchCopilotUsage function with mocked API responses
func TestFetchCopilotUsage(t *testing.T) {
	// Setup mock REST client
	mockClient := setupMockRESTClientForOrg(t, "testorg")
	
	// Replace the default REST client with our mock
	originalGetRESTClient := getRESTClientFunc
	getRESTClientFunc = func() (api.RESTClient, error) {
		return mockClient, nil
	}
	defer func() { getRESTClientFunc = originalGetRESTClient }()

	// Call the function being tested
	insights, err := FetchCopilotUsage("testorg")
	if err != nil {
		t.Fatalf("FetchCopilotUsage failed: %v", err)
	}

	// Validate the returned insights
	if len(insights) != 1 {
		t.Fatalf("Expected 1 insight, got %d", len(insights))
	}

	insight := insights[0]
	if insight.ScopeName != "testorg" {
		t.Errorf("Expected scope name testorg, got %s", insight.ScopeName)
	}

	if insight.ScopeType != "orgs" {
		t.Errorf("Expected scope type orgs, got %s", insight.ScopeType)
	}
}

// TestFetchCopilotUsageErrors tests error handling in FetchCopilotUsage
func TestFetchCopilotUsageErrors(t *testing.T) {
	// Setup mock REST client that returns an error for metrics
	mockClientWithErrors := newMockRESTClient(map[string]interface{}{
		"orgs/errororg": map[string]interface{}{
			"login": "errororg",
			"id": 12345,
		},
		// No metrics or billing responses, which will cause errors
	})
	
	originalGetRESTClient := getRESTClientFunc
	getRESTClientFunc = func() (api.RESTClient, error) {
		return mockClientWithErrors, nil
	}
	defer func() { getRESTClientFunc = originalGetRESTClient }()

	// Call the function being tested
	_, err := FetchCopilotUsage("errororg")
	
	// We expect an error because the metrics endpoint is missing
	if err == nil {
		t.Fatal("Expected an error when metrics endpoint is missing, got nil")
	}
}

// TestInvalidScopeHandling tests how the API handles invalid scopes
func TestInvalidScopeHandling(t *testing.T) {
	// Setup mock REST client that returns errors for all endpoints
	mockClientInvalidScope := newMockRESTClient(map[string]interface{}{
		// No valid organization or enterprise responses
	})
	
	originalGetRESTClient := getRESTClientFunc
	getRESTClientFunc = func() (api.RESTClient, error) {
		return mockClientInvalidScope, nil
	}
	defer func() { getRESTClientFunc = originalGetRESTClient }()

	// Call the function being tested
	_, err := FetchCopilotUsage("invalidscope")
	
	// We expect an error because the scope is invalid
	if err == nil {
		t.Fatal("Expected an error for invalid scope, got nil")
	}
	
	// Check error message
	expectedErrMsg := "invalid scope: invalidscope"
	if err.Error() != expectedErrMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedErrMsg, err.Error())
	}
}

// TestEndpointDetermination tests the determineEndpoint function
func TestEndpointDetermination(t *testing.T) {
	// Test organization endpoint
	mockOrgClient := newMockRESTClient(map[string]interface{}{
		"orgs/testorg": map[string]interface{}{
			"login": "testorg",
			"id": 12345,
		},
	})
	
	originalGetRESTClient := getRESTClientFunc
	getRESTClientFunc = func() (api.RESTClient, error) {
		return mockOrgClient, nil
	}
	
	// Test organization determination
	scopeType, err := determineEndpoint("testorg")
	if err != nil {
		t.Errorf("Unexpected error determining endpoint: %v", err)
	}
	if scopeType != "orgs" {
		t.Errorf("Expected scope type 'orgs', got '%s'", scopeType)
	}
	
	// Test enterprise endpoint
	mockEnterpriseClient := newMockRESTClient(map[string]interface{}{
		"enterprises/testent/properties/schema": []map[string]interface{}{
			{"name": "test", "value": "value"},
		},
	})
	
	getRESTClientFunc = func() (api.RESTClient, error) {
		return mockEnterpriseClient, nil
	}
	
	// Test enterprise determination
	scopeType, err = determineEndpoint("testent")
	if err != nil {
		t.Errorf("Unexpected error determining endpoint: %v", err)
	}
	if scopeType != "enterprises" {
		t.Errorf("Expected scope type 'enterprises', got '%s'", scopeType)
	}
	
	// Reset the REST client function
	getRESTClientFunc = originalGetRESTClient
}

// TestRESTClientError tests error handling when the REST client creation fails
func TestRESTClientError(t *testing.T) {
	// Mock a REST client error
	originalGetRESTClient := getRESTClientFunc
	getRESTClientFunc = func() (api.RESTClient, error) {
		return nil, fmt.Errorf("failed to create REST client")
	}
	defer func() { getRESTClientFunc = originalGetRESTClient }()
	
	// Test determineEndpoint with REST client error
	_, err := determineEndpoint("testorg")
	if err == nil {
		t.Fatal("Expected an error when REST client creation fails, got nil")
	}
	
	// Test FetchCopilotUsage with REST client error
	_, err = FetchCopilotUsage("testorg")
	if err == nil {
		t.Fatal("Expected an error when REST client creation fails, got nil")
	}
}