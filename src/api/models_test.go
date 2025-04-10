package api

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCopilotMetrics is a placeholder test to ensure the models compile correctly
// TODO: Replace with more specific tests once functionality is determined
func TestCopilotMetrics(t *testing.T) {
	assert.True(t, true) // Placeholder assertion
}

// TestCopilotMetricsDeserialization verifies that we can successfully parse
// the metrics JSON data into our model structures. This ensures our data models
// match the expected JSON format from the GitHub API.
func TestCopilotMetricsDeserialization(t *testing.T) {
	// Read test metrics from the JSON file
	data, err := os.ReadFile("testdata/metrics.json")
	if err != nil {
		t.Fatalf("Failed to read test data file: %v", err)
	}

	// Parse the JSON into our metrics structure
	var metrics []CopilotMetrics
	err = json.Unmarshal(data, &metrics)
	if err != nil {
		t.Fatalf("Failed to unmarshal test data: %v", err)
	}

	// Verify that we got data
	assert.NotEmpty(t, metrics, "Expected to parse metrics from JSON file")
	
	// Validate specific fields from the metrics to ensure proper parsing
	for _, metric := range metrics {
		// Basic validation that date is not empty
		assert.NotEmpty(t, metric.Date, "Date should not be empty")
		
		// Verify total metrics
		assert.GreaterOrEqual(t, metric.TotalActiveUsers, 0, "Total active users should be non-negative")
		assert.GreaterOrEqual(t, metric.TotalEngagedUsers, 0, "Total engaged users should be non-negative")
		
		// Check IDE chat metrics structure
		assert.GreaterOrEqual(t, metric.CopilotIDEChat.TotalEngagedUsers, 0, 
			"IDE chat total engaged users should be non-negative")
		
		// If there are editors, they should have valid data
		for _, editor := range metric.CopilotIDEChat.Editors {
			if editor.Name != "" {
				assert.GreaterOrEqual(t, editor.TotalEngagedUsers, 0, 
					"Editor total engaged users should be non-negative")
			}
		}
		
		// Check code completion metrics
		assert.GreaterOrEqual(t, metric.CopilotIDECodeCompletions.TotalEngagedUsers, 0, 
			"IDE code completions total engaged users should be non-negative")
		
		// If there are languages, they should have valid data
		for _, language := range metric.CopilotIDECodeCompletions.Languages {
			if language.Name != "" {
				assert.GreaterOrEqual(t, language.TotalEngagedUsers, 0, 
					"Language total engaged users should be non-negative")
			}
		}
	}

	// Validate top-level structure and specific data points
	if len(metrics) > 0 {
		firstMetric := metrics[0]
		
		// Verify specific fields from March 13, 2025 (assuming this is the first date in the test data)
		if firstMetric.Date == "2025-03-13" {
			// Check specific data points to ensure they match our expectations
			assert.Equal(t, 321, firstMetric.TotalActiveUsers, 
				"TotalActiveUsers should match expected value for March 13")
			
			// Test specific IDE Chat metrics
			assert.Equal(t, 147, firstMetric.CopilotIDEChat.TotalEngagedUsers, 
				"IDE Chat engaged users should match expected value")
		}
	}
}

// TestInsightStructure verifies that the Insight structure works as expected,
// including proper JSON marshaling and unmarshaling
func TestInsightStructure(t *testing.T) {
	// Create a test insight object with sample data
	insight := Insight{
		ScopeName: "test-org",
		ScopeType: "orgs",
		AdoptionUtilization: AdoptionUtilizationMetrics{
			SeatUtilizationRate: Metric{
				Value:       0.75,
				DisplayName: "Seat Utilization Rate",
				Description: "Test description",
				Category:    "Adoption & Utilization",
			},
			ActiveVsEngagedUsers: Metric{
				Value:       0.85,
				DisplayName: "Active vs. Engaged Users",
				Description: "Test description",
				Category:    "Adoption & Utilization",
			},
			// Add feature engagement rate sample data
			FeatureEngagementRate: map[string]Metric{
				"ide_chat": {
					Value:       0.60,
					DisplayName: "IDE Chat Engagement",
					Description: "Test description",
					Category:    "Feature Engagement",
				},
			},
		},
		ProductivityImpact: ProductivityImpactMetrics{
			CodeAcceptanceRate: Metric{
				Value:       0.65,
				DisplayName: "Code Acceptance Rate", 
				Description: "Test description",
				Category:    "Productivity Impact",
			},
		},
		ROICostEfficiency: ROICostEfficiencyMetrics{
			CostPerEngagedUser: Metric{
				Value:       150.25,
				DisplayName: "Cost Per Engaged User",
				Description: "Test description",
				Category:    "ROI & Cost Efficiency",
			},
		},
	}

	// Verify the structure
	assert.Equal(t, "test-org", insight.ScopeName)
	assert.Equal(t, "orgs", insight.ScopeType)
	assert.Equal(t, 0.75, insight.AdoptionUtilization.SeatUtilizationRate.Value)
	assert.Equal(t, 0.85, insight.AdoptionUtilization.ActiveVsEngagedUsers.Value)
	assert.Equal(t, 0.65, insight.ProductivityImpact.CodeAcceptanceRate.Value)
	assert.Equal(t, 150.25, insight.ROICostEfficiency.CostPerEngagedUser.Value)
	assert.Equal(t, 0.60, insight.AdoptionUtilization.FeatureEngagementRate["ide_chat"].Value)

	// Check serialization to JSON
	jsonData, err := json.Marshal(insight)
	assert.NoError(t, err, "Marshaling to JSON should not produce an error")
	
	// Deserialize from JSON to verify round-trip
	var roundTripInsight Insight
	err = json.Unmarshal(jsonData, &roundTripInsight)
	assert.NoError(t, err, "Unmarshaling from JSON should not produce an error")
	
	// Verify data survived the round trip
	assert.Equal(t, insight.ScopeName, roundTripInsight.ScopeName)
	assert.Equal(t, insight.AdoptionUtilization.SeatUtilizationRate.Value, 
		roundTripInsight.AdoptionUtilization.SeatUtilizationRate.Value)
	assert.Equal(t, insight.AdoptionUtilization.FeatureEngagementRate["ide_chat"].Value,
		roundTripInsight.AdoptionUtilization.FeatureEngagementRate["ide_chat"].Value)
	assert.Equal(t, insight.ProductivityImpact.CodeAcceptanceRate.Value,
		roundTripInsight.ProductivityImpact.CodeAcceptanceRate.Value)
}

// TestMetricStructure focuses on testing the Metric structure in isolation
func TestMetricStructure(t *testing.T) {
	// Create a test metric
	metric := Metric{
		Value:       0.95,
		DisplayName: "Test Metric",
		Description: "This is a test metric description",
		Category:    "Test Category",
	}
	
	// Verify the metric structure
	assert.Equal(t, 0.95, metric.Value)
	assert.Equal(t, "Test Metric", metric.DisplayName)
	assert.Equal(t, "This is a test metric description", metric.Description)
	assert.Equal(t, "Test Category", metric.Category)
	
	// Test JSON marshaling/unmarshaling for Metric
	jsonData, err := json.Marshal(metric)
	assert.NoError(t, err)
	
	var unmarshaledMetric Metric
	err = json.Unmarshal(jsonData, &unmarshaledMetric)
	assert.NoError(t, err)
	
	assert.Equal(t, metric.Value, unmarshaledMetric.Value)
	assert.Equal(t, metric.DisplayName, unmarshaledMetric.DisplayName)
	assert.Equal(t, metric.Description, unmarshaledMetric.Description)
	assert.Equal(t, metric.Category, unmarshaledMetric.Category)
}
