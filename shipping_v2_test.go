// shipping_v2_test.go
package shipping

import (
	"strings"
	"testing"
)

func TestCalculateShippingFee_V2(t *testing.T) {
	testCases := []struct {
		name          string
		weight        float64
		zone          string
		insured       bool
		expectedFee   float64
		expectError   bool
		errorContains string
	}{
		// ============= INVALID WEIGHT CASES (Equivalence Partition P1 & P4) =============
		{"Invalid weight - negative", -5.0, "Domestic", false, 0, true, "invalid weight"},
		{"Invalid weight - zero", 0.0, "Domestic", false, 0, true, "invalid weight"},
		{"Invalid weight - above 50kg", 51.0, "International", true, 0, true, "invalid weight"},

		// ============= INVALID ZONE CASES (Equivalence Partition P6) =============
		{"Invalid zone - empty string", 10.0, "", false, 0, true, "invalid zone"},
		{"Invalid zone - lowercase", 5.0, "domestic", false, 0, true, "invalid zone"},
		{"Invalid zone - unknown", 15.0, "Local", true, 0, true, "invalid zone"},

		// ============= BOUNDARY VALUE ANALYSIS =============
		// Lower boundary (around 0)
		{"Boundary - just above 0", 0.1, "Domestic", false, 5.0, false, ""}, // 5.0 base, no surcharge, no insurance

		// Mid boundary (around 10kg - Standard/Heavy threshold)
		{"Boundary - exactly 10kg (Standard)", 10.0, "Domestic", false, 5.0, false, ""},  // 5.0 base, no surcharge
		{"Boundary - just above 10kg (Heavy)", 10.1, "Domestic", false, 12.5, false, ""}, // 5.0 base + 7.5 surcharge

		// Upper boundary (around 50kg)
		{"Boundary - exactly 50kg (Heavy)", 50.0, "International", false, 27.5, false, ""}, // 20.0 base + 7.5 surcharge
		{"Boundary - above 50kg (Invalid)", 50.1, "Express", false, 0, true, "invalid weight"},

		// ============= EQUIVALENCE PARTITIONS FOR VALID CASES =============

		// P2: Standard Package (0 < weight ≤ 10) with P5: Valid Zones
		{"Standard Domestic uninsured", 5.0, "Domestic", false, 5.0, false, ""},            // 5.0 base
		{"Standard International uninsured", 8.0, "International", false, 20.0, false, ""}, // 20.0 base
		{"Standard Express uninsured", 3.0, "Express", false, 30.0, false, ""},             // 30.0 base

		// P3: Heavy Package (10 < weight ≤ 50) with P5: Valid Zones
		{"Heavy Domestic uninsured", 15.0, "Domestic", false, 12.5, false, ""},           // 5.0 base + 7.5 surcharge
		{"Heavy International uninsured", 25.0, "International", false, 27.5, false, ""}, // 20.0 base + 7.5 surcharge
		{"Heavy Express uninsured", 35.0, "Express", false, 37.5, false, ""},             // 30.0 base + 7.5 surcharge

		// ============= INSURANCE TESTING (P7: Insured = true) =============

		// Standard packages with insurance
		{"Standard Domestic insured", 5.0, "Domestic", true, 5.075, false, ""},          // 5.0 + (5.0 * 0.015)
		{"Standard International insured", 8.0, "International", true, 20.3, false, ""}, // 20.0 + (20.0 * 0.015)
		{"Standard Express insured", 3.0, "Express", true, 30.45, false, ""},            // 30.0 + (30.0 * 0.015)

		// Heavy packages with insurance
		{"Heavy Domestic insured", 15.0, "Domestic", true, 12.6875, false, ""},           // 12.5 + (12.5 * 0.015)
		{"Heavy International insured", 25.0, "International", true, 27.9125, false, ""}, // 27.5 + (27.5 * 0.015)
		{"Heavy Express insured", 35.0, "Express", true, 38.0625, false, ""},             // 37.5 + (37.5 * 0.015)

		// ============= COMPREHENSIVE BOUNDARY + INSURANCE COMBINATIONS =============
		{"Boundary 10kg International insured", 10.0, "International", true, 20.3, false, ""}, // 20.0 + (20.0 * 0.015)
		{"Boundary 10.1kg Express insured", 10.1, "Express", true, 38.0625, false, ""},        // 37.5 + (37.5 * 0.015)
		{"Boundary 50kg Domestic insured", 50.0, "Domestic", true, 12.6875, false, ""},        // 12.5 + (12.5 * 0.015)
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fee, err := CalculateShippingFee(tc.weight, tc.zone, tc.insured)

			// Check error expectations
			if tc.expectError {
				if err == nil {
					t.Fatalf("Expected error containing '%s', but got nil", tc.errorContains)
				}
				if !strings.Contains(err.Error(), tc.errorContains) {
					t.Errorf("Expected error to contain '%s', but got: %v", tc.errorContains, err)
				}
			} else {
				// Check that we did NOT get an error when one wasn't expected
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
				// Check if the calculated fee is correct (with small tolerance for floating point)
				if abs(fee-tc.expectedFee) > 0.001 {
					t.Errorf("Expected fee %.4f, but got %.4f", tc.expectedFee, fee)
				}
			}
		})
	}
}

// Helper function for floating point comparison
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func TestCalculateShippingFeeBasic(t *testing.T) {
	testCases := []struct {
		name          string
		weight        float64
		zone          string
		expectedFee   float64
		expectError   bool
		errorContains string
	}{
		// ============= INVALID WEIGHT CASES =============
		{"Invalid weight - negative", -5.0, "Domestic", 0, true, "invalid weight"},
		{"Invalid weight - zero", 0.0, "Domestic", 0, true, "invalid weight"},
		{"Invalid weight - above 50kg", 51.0, "International", 0, true, "invalid weight"},
		{"Invalid weight - exactly 50kg boundary", 50.1, "Express", 0, true, "invalid weight"},

		// ============= INVALID ZONE CASES =============
		{"Invalid zone - empty string", 10.0, "", 0, true, "invalid zone"},
		{"Invalid zone - lowercase", 5.0, "domestic", 0, true, "invalid zone"},
		{"Invalid zone - unknown zone", 15.0, "Local", 0, true, "invalid zone"},
		{"Invalid zone - partial match", 8.0, "Dom", 0, true, "invalid zone"},

		// ============= VALID DOMESTIC ZONE CASES =============
		{"Domestic - minimum valid weight", 0.1, "Domestic", 5.1, false, ""},   // 5.0 + (0.1 * 1.0)
		{"Domestic - small weight", 5.0, "Domestic", 10.0, false, ""},          // 5.0 + (5.0 * 1.0)
		{"Domestic - medium weight", 15.0, "Domestic", 20.0, false, ""},        // 5.0 + (15.0 * 1.0)
		{"Domestic - maximum valid weight", 50.0, "Domestic", 55.0, false, ""}, // 5.0 + (50.0 * 1.0)

		// ============= VALID INTERNATIONAL ZONE CASES =============
		{"International - minimum valid weight", 0.1, "International", 20.25, false, ""},  // 20.0 + (0.1 * 2.5)
		{"International - small weight", 5.0, "International", 32.5, false, ""},           // 20.0 + (5.0 * 2.5)
		{"International - medium weight", 15.0, "International", 57.5, false, ""},         // 20.0 + (15.0 * 2.5)
		{"International - maximum valid weight", 50.0, "International", 145.0, false, ""}, // 20.0 + (50.0 * 2.5)

		// ============= VALID EXPRESS ZONE CASES =============
		{"Express - minimum valid weight", 0.1, "Express", 30.5, false, ""},   // 30.0 + (0.1 * 5.0)
		{"Express - small weight", 5.0, "Express", 55.0, false, ""},           // 30.0 + (5.0 * 5.0)
		{"Express - medium weight", 15.0, "Express", 105.0, false, ""},        // 30.0 + (15.0 * 5.0)
		{"Express - maximum valid weight", 50.0, "Express", 280.0, false, ""}, // 30.0 + (50.0 * 5.0)

		// ============= BOUNDARY VALUE ANALYSIS =============
		{"Boundary - just above 0", 0.01, "Domestic", 5.01, false, ""},
		{"Boundary - exactly 1kg", 1.0, "International", 22.5, false, ""},
		{"Boundary - exactly 10kg", 10.0, "Express", 80.0, false, ""},
		{"Boundary - exactly 50kg", 50.0, "Domestic", 55.0, false, ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fee, err := CalculateShippingFeeBasic(tc.weight, tc.zone)

			// Check error expectations
			if tc.expectError {
				if err == nil {
					t.Fatalf("Expected error containing '%s', but got nil", tc.errorContains)
				}
				if !strings.Contains(err.Error(), tc.errorContains) {
					t.Errorf("Expected error to contain '%s', but got: %v", tc.errorContains, err)
				}
			} else {
				// Check that we did NOT get an error when one wasn't expected
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
				// Check if the calculated fee is correct (with small tolerance for floating point)
				if abs(fee-tc.expectedFee) > 0.001 {
					t.Errorf("Expected fee %.4f, but got %.4f", tc.expectedFee, fee)
				}
			}
		})
	}
}
