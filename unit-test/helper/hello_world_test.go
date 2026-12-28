package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkTable(b *testing.B){
	benchmarks := []struct{
		name string
		request string
	}{
		{
			name: "aryo",
			request: "aryo",
		},
		{
			name: "bimo cihuy cihuy cihuy",
			request: "bimo cihuy cihuy cihuy",
		},
		{
			name: "aurel urel rel urel",
			request: "aurel urel rel urel",
		},
	}

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				helloWorld(benchmark.request)
			} 
		})
	}
}


func BenchmarkSub(b *testing.B) {
	b.Run("aryo", func(b *testing.B) {
		for b.Loop() {
			helloWorld("aryo")
		}
	})
	b.Run("bimo", func(b *testing.B) {
		for b.Loop() {
			helloWorld("bimo")
		}
	})
}

func BenchmarkHelloWorldAryo(b *testing.B) {
	for b.Loop() {
		helloWorld("aryo")
	}
}
func BenchmarkHelloWorldBimo(b *testing.B) {
	for b.Loop() {
		helloWorld("aryo")
	}
}

func TestTableHelloWorld(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "Aryo",
			request:  "Aryo",
			expected: "hello world Aryo",
		},
		{
			name:     "Bimo",
			request:  "Bimo",
			expected: "hello world Bimo",
		},
		{
			name:     "Prakoso",
			request:  "Prakoso",
			expected: "hello world Prakoso",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := helloWorld(test.request)
			require.Equal(t, test.expected, result)
		})
	}
}

func TestMain(m *testing.M) {
	// before
	fmt.Println("BEFORE UNIT TEST")
	m.Run()

	// after
	fmt.Println("AFTER UNIT TEST")
}

func TestSubTest(t *testing.T) {
	t.Run("aryo", func(t *testing.T) {
		result := helloWorld("aryo")
		require.Equal(t, "hello world aryo", result, "Result must be hello world aryo")
		fmt.Println("TestHelloWorld with Assert Done")
	})
	t.Run("bimo", func(t *testing.T) {
		result := helloWorld("bimo")
		require.Equal(t, "hello world bimo", result, "Result must be hello world bimo")
		fmt.Println("TestHelloWorld with Assert Done")
	})
}

// jangan sampe ada return value
func TestHelloWorld(t *testing.T) {
	result := helloWorld("aryo")
	if result != "hello world aryo" {
		t.Error("Harusnya hello world aryo")
	}

	fmt.Println("aryo done")
}
func TestHelloWorldBimo(t *testing.T) {
	result := helloWorld("bimo")
	if result != "hello world bimo" {
		t.Fatal("harusnya hello world bimo")
	}

	fmt.Println("bimo done")
}

func TestHelloWorldAssertion(t *testing.T) {
	result := helloWorld("aryo")
	assert.Equal(t, "hello world aryo", result, "Result must be hello world aryo")
	fmt.Println("TestHelloWorld with Assert Done")
}

func TestSkip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("windows jelek gabisa")
	}

	result := helloWorld("aryo")
	assert.Equal(t, "hello world aryo", result, "Result must be hello world aryo")
	fmt.Println("done")
}
