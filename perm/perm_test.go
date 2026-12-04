//line perm/perm.gw:37
package perm

import (
	"sort"
	"testing"
)

//line perm/perm.gw:447
func isSorted(slice []int) bool {
	return sort.IntsAreSorted(slice)
}

//line perm/perm.gw:163
func TestNewPermutationGenerator(t *testing.T) {
	tests := []struct {
		name string
		seed int64
	}{
		{"with specific seed", 12345},
		{"with zero seed", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewPermutationGenerator(tt.seed)
			if gen == nil {
				t.Fatal("NewPermutationGenerator returned nil")
			}
			if gen.rng == nil {
				t.Fatal("Generator's RNG is nil")
			}
		})
	}
}

//line perm/perm.gw:187
func TestNewDefaultGenerator(t *testing.T) {
	gen := NewDefaultGenerator()
	if gen == nil {
		t.Fatal("NewDefaultGenerator returned nil")
	}
	if gen.rng == nil {
		t.Fatal("Generator's RNG is nil")
	}
}

//line perm/perm.gw:199
func TestGenerate(t *testing.T) {
	gen := NewPermutationGenerator(12345) // Fixed seed for reproducibility

	tests := []struct {
		name    string
		n, m    int
		wantLen int
		wantNil bool
	}{
		{"valid input", 10, 5, 5, false},
		{"m equals n", 5, 5, 5, false},
		{"m equals 1", 10, 1, 1, false},
		{"zero m", 10, 0, 0, true},
		{"negative m", 10, -1, 0, true},
		{"zero n", 0, 5, 0, true},
		{"negative n", -1, 5, 0, true},
		{"m greater than n", 5, 10, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.Generate(tt.n, tt.m)

			if tt.wantNil {
				if result != nil {
					t.Errorf("Generate(%d, %d) = %v, want nil", tt.n, tt.m, result)
				}
				return
			}

			if result == nil {
				t.Fatalf("Generate(%d, %d) = nil, want non-nil slice", tt.n, tt.m)
			}

			if len(result) != tt.wantLen {
				t.Errorf("Generate(%d, %d) length = %d, want %d",
					tt.n, tt.m, len(result), tt.wantLen)
			}
		})
	}
}

//line perm/perm.gw:243
func TestGenerateProperties(t *testing.T) {
	gen := NewPermutationGenerator(12345)
	n, m := 20, 8

	result := gen.Generate(n, m)
	if result == nil {
		t.Fatal("Generate returned nil for valid input")
	}

	// Test 1: All elements should be unique
	seen := make(map[int]bool)
	for _, val := range result {
		if seen[val] {
			t.Errorf("Duplicate element found: %d", val)
		}
		seen[val] = true
	}

	// Test 2: All elements should be in range [1, n]
	for _, val := range result {
		if val < 1 || val > n {
			t.Errorf("Element %d out of range [1, %d]", val, n)
		}
	}

	// Test 3: Length should be exactly m
	if len(result) != m {
		t.Errorf("Result length = %d, want %d", len(result), m)
	}
}

//line perm/perm.gw:276
func TestGenerateReproducibility(t *testing.T) {
	seed := int64(42)
	n, m := 10, 5

	gen1 := NewPermutationGenerator(seed)
	result1 := gen1.Generate(n, m)

	gen2 := NewPermutationGenerator(seed)
	result2 := gen2.Generate(n, m)

	if len(result1) != len(result2) {
		t.Fatalf("Results have different lengths: %d vs %d",
			len(result1), len(result2))
	}

	for i := range result1 {
		if result1[i] != result2[i] {
			t.Errorf("Results differ at index %d: %d vs %d",
				i, result1[i], result2[i])
		}
	}
}

//line perm/perm.gw:301
func TestGenerateChannel(t *testing.T) {
	gen := NewPermutationGenerator(12345)
	n, m := 10, 5

	ch := gen.GenerateChannel(n, m)
	var result []int

	for val := range ch {
		result = append(result, val)
	}

	// Test properties similar to Generate
	if len(result) != m {
		t.Errorf("Channel produced %d elements, want %d", len(result), m)
	}

	// Check uniqueness
	seen := make(map[int]bool)
	for _, val := range result {
		if seen[val] {
			t.Errorf("Duplicate element found: %d", val)
		}
		seen[val] = true
	}

	// Check range
	for _, val := range result {
		if val < 1 || val > n {
			t.Errorf("Element %d out of range [1, %d]", val, n)
		}
	}
}

//line perm/perm.gw:336
func TestGlobalFunctions(t *testing.T) {
	n, m := 10, 5

	// Test Generate
	result := Generate(n, m)
	if result == nil {
		t.Fatal("Global Generate returned nil")
	}
	if len(result) != m {
		t.Errorf("Global Generate length = %d, want %d", len(result), m)
	}

	// Test GenerateChannel
	ch := GenerateChannel(n, m)
	var channelResult []int
	for val := range ch {
		channelResult = append(channelResult, val)
	}
	if len(channelResult) != m {
		t.Errorf("Global GenerateChannel length = %d, want %d",
			len(channelResult), m)
	}
}

//line perm/perm.gw:362
func TestDistribution(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping distribution test in short mode")
	}

	n, m := 10, 3
	iterations := 1000
	counts := make(map[int]int)

//line perm/perm.gw:371

//line perm/perm.gw:383
	for range iterations {
		gen := NewPermutationGenerator(0) // Random seed each time
		result := gen.Generate(n, m)
		for _, val := range result {
			counts[val]++
		}
	}

//line perm/perm.gw:372

//line perm/perm.gw:392
	expectedFreq := float64(m*iterations) / float64(n)
	tolerance := expectedFreq * 0.3 // 30\% tolerance

	for i := 1; i <= n; i++ {
		freq := float64(counts[i])
		if freq < expectedFreq-tolerance || freq > expectedFreq+tolerance {
			t.Logf("Number %d appeared %d times, expected around %.1f (tolerance: ±%.1f)",
				i, counts[i], expectedFreq, tolerance)
		}
	}

//line perm/perm.gw:373

	// Just log the distribution for manual inspection
	t.Logf("Distribution over %d iterations:", iterations)
	for i := 1; i <= n; i++ {
		t.Logf("  %d: %d times (%.1f%%)",
			i, counts[i], float64(counts[i]*100)/float64(m*iterations))
	}
}

//line perm/perm.gw:405
func TestEdgeCases(t *testing.T) {
	gen := NewPermutationGenerator(12345)

	tests := []struct {
		name string
		n, m int
	}{
		{"n=1, m=1", 1, 1},
		{"large n, small m", 1000000, 1},
		{"large n, large m", 1000, 999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.Generate(tt.n, tt.m)
			if result == nil {
				t.Fatalf("Generate(%d, %d) returned nil", tt.n, tt.m)
			}
			if len(result) != tt.m {
				t.Errorf("Generate(%d, %d) length = %d, want %d",
					tt.n, tt.m, len(result), tt.m)
			}

//line perm/perm.gw:428

//line perm/perm.gw:434
			seen := make(map[int]bool)
			for _, val := range result {
				if val < 1 || val > tt.n {
					t.Errorf("Element %d out of range [1, %d]", val, tt.n)
				}
				if seen[val] {
					t.Errorf("Duplicate element: %d", val)
				}
				seen[val] = true
			}

//line perm/perm.gw:429
		})
	}
}

//line perm/perm.gw:453
func TestRandomness(t *testing.T) {
	gen := NewPermutationGenerator(0) // Random seed
	n, m := 20, 10
	sortedCount := 0
	iterations := 100

	for range iterations {
		result := gen.Generate(n, m)
		if isSorted(result) {
			sortedCount++
		}
	}

	// It's extremely unlikely that all results are sorted if truly random
	if sortedCount == iterations {
		t.Errorf("All %d iterations produced sorted results, suspicious", iterations)
	}

	t.Logf("Out of %d iterations, %d were sorted (%.1f%%)",
		iterations, sortedCount, float64(sortedCount*100)/float64(iterations))
}

//line perm/perm.gw:477
func BenchmarkGenerate(b *testing.B) {
	gen := NewPermutationGenerator(12345)

	benchmarks := []struct {
		name string
		n, m int
	}{
		{"small", 100, 10},
		{"medium", 1000, 100},
		{"large", 10000, 1000},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				gen.Generate(bm.n, bm.m)
			}
		})
	}
}

//line perm/perm.gw:499
func BenchmarkGenerateChannel(b *testing.B) {
	gen := NewPermutationGenerator(12345)
	n, m := 1000, 100

	b.Run("channel", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			ch := gen.GenerateChannel(n, m)
			for range ch {
				// Consume all values
			}
		}
	})
}
