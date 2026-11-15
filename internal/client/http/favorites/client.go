package favorites

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// добавляет объявление в избранное
func HttpPostFavorite(t *testing.T, token, adID string) *http.Response {
	body := map[string]string{"advertisement_id": adID}
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Post(path.FavoritesPath).
		JSON(body).
		Expect(t).
		End().Response
}

// получает список избранного
func HttpGetFavorites(t *testing.T, token string) *http.Response {
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Get(path.FavoritesPath).
		Expect(t).
		End().Response
}

// удаляет объявление из избранного
func HttpDeleteFavorite(t *testing.T, token, adID string) *http.Response {
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Delete(path.FavoritesPath + "/" + adID).
		Expect(t).
		End().Response
}
