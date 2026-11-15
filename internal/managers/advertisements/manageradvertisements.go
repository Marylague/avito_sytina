package advertisements

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
)

// ищет объявления по подстроке и возвращает типизированный список
func GetAdvertisementsList(t *testing.T, token, text string) models.AdvertisementsListResponse {
	raw := advertisements.HttpGetAdvertisements(t, token, text)
	defer raw.Body.Close()

	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)

	var resp models.AdvertisementsListResponse
	require.NoError(t, json.Unmarshal(body, &resp))

	return resp
}

// ищет любое объявление, которое не принадлежит текущему пользователю
func FindForeignAdvertisementID(t *testing.T, token, currentUserID string) string {
	list := GetAdvertisementsList(t, token, "") // все объявления

	for _, item := range list.Items {
		if item.UserId != currentUserID && item.Id != "" {
			return item.Id
		}
	}

	t.Fatal("не удалось найти чужое объявление. Попробуй создать объявление с другого аккаунта")
	return ""
}
