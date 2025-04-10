package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

// randomizeInt returns a randomized integer value within ±30% of the original value
func randomizeInt(value int) int {
	if value == 0 {
		// For zero values, return 0 or a small random number
		return rand.Intn(3)
	}

	// Calculate a random change between -30% and +30%
	change := float64(value) * (rand.Float64()*0.6 - 0.3)
	newValue := value + int(change)

	// Ensure the value is at least 0
	if newValue < 0 {
		newValue = 0
	}

	return newValue
}

// randomizeDate shifts the date forward or backward by up to 5 days
// while maintaining the same format
func randomizeDate(dateStr string) string {
	// Parse the date string
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		// If parsing fails, return the original string
		return dateStr
	}

	// Generate a random number of days between -5 and +5
	days := rand.Intn(11) - 5

	// Add the random number of days to the date
	randomizedDate := date.AddDate(0, 0, days)

	// Return the randomized date in the same format
	return randomizedDate.Format("2006-01-02")
}

// randomizeValue recursively processes a JSON value and randomizes numeric and date fields
func randomizeValue(v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		// Process each field in the map
		for key, value := range val {
			if key == "date" {
				if dateStr, ok := value.(string); ok {
					val[key] = randomizeDate(dateStr)
				}
			} else {
				val[key] = randomizeValue(value)
			}
		}
		return val

	case []interface{}:
		// Process each element in the array
		for i, element := range val {
			val[i] = randomizeValue(element)
		}
		return val

	case float64:
		// Randomize numeric values
		return float64(randomizeInt(int(val)))

	default:
		// Return other types unchanged
		return val
	}
}

func main() {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	// Define command-line flags
	inputFile := flag.String("input", "/workspaces/gh-copilot-insights/src/api/testdata/metrics.json", "Path to input metrics.json file")
	outputFile := flag.String("output", "", "Path to output file (defaults to input file)")
	flag.Parse()

	// If output file is not specified, use the input file
	if *outputFile == "" {
		*outputFile = *inputFile
	}

	// Ensure the directory for the output file exists
	err := os.MkdirAll(filepath.Dir(*outputFile), 0755)
	if err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		os.Exit(1)
	}

	// Read the input JSON file
	data, err := os.ReadFile(*inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		os.Exit(1)
	}

	// Parse JSON data
	var jsonData []interface{}
	err = json.Unmarshal(data, &jsonData)
	if err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	// Randomize the data
	for i, entry := range jsonData {
		jsonData[i] = randomizeValue(entry)
	}

	// Convert the modified data back to JSON
	randomizedData, err := json.MarshalIndent(jsonData, "", "  ")
	if err != nil {
		fmt.Printf("Error generating JSON: %v\n", err)
		os.Exit(1)
	}

	// Write the randomized data to the output file
	err = os.WriteFile(*outputFile, randomizedData, 0644)
	if err != nil {
		fmt.Printf("Error writing output file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully randomized metrics data from %s to %s\n", *inputFile, *outputFile)
}
