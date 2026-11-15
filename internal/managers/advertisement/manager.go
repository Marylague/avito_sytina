package advertisement

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	client "api-tests-template/internal/client/http/advertisement"
	"api-tests-template/internal/managers/advertisements/models"
)

// создаёт объявление и возвращает типизированный ответ
func CreateAdvertisement(t *testing.T, token, title, description string, price float64, quantity int, photoPaths ...string) models.AdvertisementCreateResponse {
	raw := client.HttpPostAdvertisement(t, token, title, description, price, quantity, photoPaths...)
	defer raw.Body.Close()

	require.Equal(t, http.StatusCreated, raw.StatusCode, "ожидался 201 при создании")

	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)

	var resp models.AdvertisementCreateResponse
	require.NoError(t, json.Unmarshal(body, &resp))
	return resp
}

// возвращает объявление по id
func GetAdvertisementByID(t *testing.T, id string) models.AdvertisementResponse {
	raw := client.HttpGetAdvertisementByID(t, id)
	defer raw.Body.Close()

	require.Equal(t, http.StatusOK, raw.StatusCode)

	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)

	var resp models.AdvertisementResponse
	require.NoError(t, json.Unmarshal(body, &resp))
	return resp
}

// удаляет объявление
func DeleteAdvertisement(t *testing.T, token, id string) {
	raw := client.HttpDeleteAdvertisement(t, token, id)
	defer raw.Body.Close()
	require.Equal(t, http.StatusNoContent, raw.StatusCode)
}

// возвращает список фото
func GetPhotos(t *testing.T, token, id string) []models.PhotoResponse {
	raw := client.HttpGetAdvertisementPhotos(t, token, id)
	defer raw.Body.Close()
	require.Equal(t, http.StatusOK, raw.StatusCode)

	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)

	var photos []models.PhotoResponse
	require.NoError(t, json.Unmarshal(body, &photos))
	return photos
}

// для негативных тестов (возвращает сырой response)
func CreateAdvertisementRaw(t *testing.T, token, title, description string, price float64, quantity int, photoPaths ...string) *http.Response {
	return client.HttpPostAdvertisement(t, token, title, description, price, quantity, photoPaths...)
}
