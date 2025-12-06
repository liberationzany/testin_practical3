# Shipping Fee Calculator - Testing Project

A Go project demonstrating comprehensive unit testing methodologies for a shipping fee calculation system. This project includes two versions of shipping calculation functions with extensive test coverage using various testing techniques.

## 📋 Overview

This project implements shipping fee calculation logic with the following features:

- **Basic Version**: Simple weight-based shipping calculations for different zones
- **Advanced Version (V2)**: Enhanced calculations with heavy package surcharges and optional insurance
- **Comprehensive Test Suite**: Demonstrates equivalence partitioning, boundary value analysis, and edge case testing

## 🚀 Getting Started

### Prerequisites

- Go 1.24.5 or later
- Basic understanding of Go programming and testing

### Installation

1. Clone or download this repository to your local machine
2. Navigate to the project directory:
   ```powershell
   cd "C:\Users\HP\OneDrive\Desktop\Practical3_Testing"
   ```

3. Verify Go installation:
   ```powershell
   go version
   ```

### Running the Tests

Execute all tests with coverage:
```powershell
go test -cover
```

Run tests with verbose output:
```powershell
go test -v
```

Generate detailed coverage report:
```powershell
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## 📦 Project Structure

```
├── go.mod                 # Go module definition
├── shipping.go            # Basic shipping calculator implementation
├── shipping_v2.go         # Enhanced shipping calculator with insurance
├── shipping_v2_test.go    # Comprehensive test suite
├── coverage.out           # Coverage report (generated)
├── coverage/              # HTML coverage reports (generated)
└── README.md              # This file
```

## 🧮 Shipping Calculation Logic

### Basic Version (`CalculateShippingFeeBasic`)

**Input Parameters:**
- `weight` (float64): Package weight in kg (must be > 0 and ≤ 50)
- `zone` (string): Shipping zone ("Domestic", "International", "Express")

**Pricing Rules:**
- **Domestic**: $5.00 base + $1.00 per kg
- **International**: $20.00 base + $2.50 per kg  
- **Express**: $30.00 base + $5.00 per kg

### Enhanced Version (`CalculateShippingFee`)

**Input Parameters:**
- `weight` (float64): Package weight in kg (must be > 0 and ≤ 50)
- `zone` (string): Shipping zone ("Domestic", "International", "Express")
- `insured` (bool): Whether to add insurance coverage

**Enhanced Pricing Rules:**
- **Base Fees**: Same as basic version
- **Heavy Package Surcharge**: +$7.50 for packages > 10kg
- **Insurance**: 1.5% of subtotal (base fee + surcharge) when enabled

## 🧪 Testing Methodology

This project demonstrates several important testing techniques:

### 1. Equivalence Partitioning
Tests are organized into distinct partitions:
- **P1**: Invalid weights (≤ 0)
- **P2**: Standard packages (0 < weight ≤ 10kg)
- **P3**: Heavy packages (10 < weight ≤ 50kg)  
- **P4**: Overweight packages (> 50kg)
- **P5**: Valid shipping zones
- **P6**: Invalid shipping zones
- **P7**: Insurance enabled/disabled

### 2. Boundary Value Analysis
Critical boundaries tested:
- Weight boundaries: 0, 0.1, 10.0, 10.1, 50.0, 50.1
- Zone validation: exact matches vs. case sensitivity
- Floating-point precision handling

### 3. Edge Case Coverage
- Negative weights
- Zero weights
- Empty/invalid zone strings
- Case-sensitive zone validation
- Floating-point arithmetic precision

## 📊 Test Coverage

The test suite achieves comprehensive coverage across:
- All function entry points
- All conditional branches
- Error handling paths
- Edge cases and boundary conditions

Current test coverage: **100%** (both functions fully tested)

## 🔍 Example Usage

```go
package main

import (
    "fmt"
    "log"
)

func main() {
    // Basic shipping calculation
    fee1, err := CalculateShippingFeeBasic(5.0, "Domestic")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Basic fee: $%.2f\n", fee1) // Output: Basic fee: $10.00

    // Enhanced shipping calculation with insurance
    fee2, err := CalculateShippingFee(15.0, "International", true)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Enhanced fee: $%.2f\n", fee2) // Output: Enhanced fee: $27.91
}
```

## 🎯 Learning Objectives

This project demonstrates:
- **Unit Testing Best Practices**: Comprehensive test case design
- **Test-Driven Development**: Function validation through systematic testing
- **Error Handling**: Proper validation and error reporting
- **Code Coverage**: Achieving and measuring test coverage
- **Go Testing Framework**: Using Go's built-in testing tools effectively


## 📝 Notes

- All monetary calculations use `float64` for simplicity
- Insurance calculations use 1.5% (0.015) of the subtotal
- Weight validation enforces realistic shipping limits (0-50kg)
- Zone names are case-sensitive and must match exactly
