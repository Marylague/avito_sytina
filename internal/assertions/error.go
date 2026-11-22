package assertions

import (
	"api-tests-template/internal/managers/advertisements/models"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// проверяет, что тело ответа содержит непустые поля error и message
func AssertError(t *testing.T, raw *http.Response) {
	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err, "не удалось прочитать тело ответа с ошибкой")

	var errResp models.ErrorResponse
	require.NoError(t, json.Unmarshal(body, &errResp), "тело ответа не соответствует модели ErrorResponse")
	require.NotEmpty(t, errResp.Error, "поле error в ответе с ошибкой пустое")
	require.NotEmpty(t, errResp.Message, "поле message в ответе с ошибкой пустое")
}
