package favorites

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	client "api-tests-template/internal/client/http/favorites"
	"api-tests-template/internal/managers/favorites/models"
)

// добавляет в избранное
func AddToFavorites(t *testing.T, token, adID string) models.FavoriteResponse {
	raw := client.HttpPostFavorite(t, token, adID)
	defer raw.Body.Close()
	require.Equal(t, http.StatusCreated, raw.StatusCode)

	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)

	var resp models.FavoriteResponse
	require.NoError(t, json.Unmarshal(body, &resp))
	return resp
}

// возвращает список избранного
func GetFavoritesList(t *testing.T, token string) models.FavoriteListResponse {
	raw := client.HttpGetFavorites(t, token)
	defer raw.Body.Close()
	require.Equal(t, http.StatusOK, raw.StatusCode)

	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)

	var resp models.FavoriteListResponse
	require.NoError(t, json.Unmarshal(body, &resp))
	return resp
}

// для негативных
func AddToFavoritesRaw(t *testing.T, token, adID string) *http.Response {
	return client.HttpPostFavorite(t, token, adID)
}

// удаляет из избранного и возврщает сырой response
func RemoveFromFavoritesRaw(t *testing.T, token, adID string) *http.Response {
	return client.HttpDeleteFavorite(t, token, adID)
}

// для негативных тестов получения списка (возвращает сырой response)
func GetFavoritesListRaw(t *testing.T, token string) *http.Response {
	return client.HttpGetFavorites(t, token)
}
