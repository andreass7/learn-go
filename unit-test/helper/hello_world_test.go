package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTableHelloWorld(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "Eko",
			request:  "Eko",
			expected: "Hello Eko",
		},
		{
			name:     "Andre",
			request:  "Andre",
			expected: "Hello Andre",
		},
		{
			name:     "Adi",
			request:  "Adi",
			expected: "Hello Adi",
		},
		{
			name:     "Ikan",
			request:  "Ikan",
			expected: "Hello Ikan",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			require.Equal(t, test.expected, result)
		})
	}

}

func TestSubTest(t *testing.T) {
	t.Run("Eko", func(t *testing.T) {
		result := HelloWorld("Eko")
		require.Equal(t, "Hello Eko", result, "Result must be 'Hello Eko'")
	})
	t.Run("Andre", func(t *testing.T) {
		result := HelloWorld("Andre")
		require.Equal(t, "Hello Andre", result, "Result must be 'Hello Andre'")
	})
}

func TestMain(m *testing.M) {
	// before
	fmt.Println("Before Unit Test")

	m.Run()

	// after
	fmt.Println("After Unit Test")
}

func TestHelloWorld(t *testing.T) {
	result := HelloWorld("Eko")
	if result != "Hello Eko" {
		t.Error("Test HelloWorld Failed") // kode dibawah di lanjutkan. contoh lain fail
	}
	fmt.Println("Test HelloWorld Success EKo")
}

func TestHelloWorldAssert(t *testing.T) {
	result := HelloWorld("Eko")
	assert.Equal(t, "Hello Eko", result, "Result must be 'Hello Eko'")
	fmt.Println("Test HelloWorld with Assert Success EKo")
}

func TestHelloWorldRequire(t *testing.T) {
	result := HelloWorld("Eko")
	require.Equal(t, "Hello Eko", result, "Result must be 'Hello Eko'")
	fmt.Println("Test HelloWorld with Require Success EKo")
}

func TestHelloWorldAndre(t *testing.T) {
	result := HelloWorld("Andre")
	if result != "Hello Andre" {
		t.Fatal("Test HelloWorld Failed") // kode dibawah tidak dilanjutkan. contoh lain failnow
	}

	fmt.Println("Test HelloWorld Success Andre")
}

func TestSkip(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("Cannot run on mac")
	}
	result := HelloWorld("Eko")
	require.Equal(t, "Hello Eko", result, "Result must be 'Hello Eko'")
}
