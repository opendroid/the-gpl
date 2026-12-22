package clients

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test_getAnthropicAPIKey_environment verifies the environment fallback is used
// when no project is configured. An empty project short-circuits the Secret
// Manager lookup, so this test never touches the network.
func Test_getAnthropicAPIKey_environment(t *testing.T) {
	t.Setenv(anthropicProjectEnv, "")
	t.Setenv(anthropicAPIKeyEnv, "sk-ant-test-key")

	key, err := getAnthropicAPIKey(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "sk-ant-test-key", key)
}

// Test_getAnthropicAPIKey_missing verifies the error when neither Secret Manager
// nor the environment can supply a key.
func Test_getAnthropicAPIKey_missing(t *testing.T) {
	t.Setenv(anthropicProjectEnv, "")
	t.Setenv(anthropicAPIKeyEnv, "")

	_, err := getAnthropicAPIKey(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), anthropicAPIKeyEnv)
}

// Test_secretKey checks that a key read from Secret Manager loses the white
// space a text editor or echo leaves around it, and that an empty secret is an
// error, so the caller falls back to the environment.
func Test_secretKey(t *testing.T) {
	for _, data := range []string{"sk-ant-test", "sk-ant-test\n", " sk-ant-test\r\n", "\tsk-ant-test "} {
		key, err := secretKey([]byte(data))
		assert.NoError(t, err, "%q", data)
		assert.Equal(t, "sk-ant-test", key, "%q", data)
	}
	for _, data := range []string{"", "\n", "  "} {
		_, err := secretKey([]byte(data))
		assert.Error(t, err, "%q", data)
	}
}
