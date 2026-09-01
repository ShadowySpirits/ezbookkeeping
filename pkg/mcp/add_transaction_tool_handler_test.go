package mcp

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMCPAddTransactionResponsePreservesLargeTransactionId(t *testing.T) {
	response := MCPAddTransactionResponse{
		Success:       true,
		TransactionId: "9007199254740993",
	}

	data, err := json.Marshal(response)
	require.NoError(t, err)
	assert.JSONEq(t, `{"success":true,"transaction_id":"9007199254740993"}`, string(data))
}
