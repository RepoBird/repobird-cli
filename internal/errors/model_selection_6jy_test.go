package errors

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelSelection6JyPublicErrorCodes(t *testing.T) {
	for _, body := range []string{
		`{"code":"MODEL_CATALOG_UNAVAILABLE","message":"Catalog unavailable","details":{"policyHash":"internal-value"}}`,
		`{"error":"MODEL_CATALOG_UNAVAILABLE","message":"Catalog unavailable","details":{"workerProfile":"internal-value"}}`,
	} {
		message := FormatUserError(ParseAPIError(503, []byte(body)))
		require.Equal(t, "MODEL_CATALOG_UNAVAILABLE: Catalog unavailable", message)
		require.NotContains(t, message, "internal-value")
	}
}
