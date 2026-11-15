package advertisement

import (
	"net/http"
	"strconv"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// создаёт объявление
func HttpPostAdvertisement(t *testing.T, token, title, description string, price float64, quantity int, photoPaths ...string) *http.Response {
	req := apiRunner.GetRunner().
		Auth(token).
		Create().
		Post(path.AdvertisementPath).
		MultipartFormData("title", title).
		MultipartFormData("description", description).
		MultipartFormData("price", strconv.FormatFloat(price, 'f', -1, 64)).
		MultipartFormData("quantity", strconv.Itoa(quantity))

	if len(photoPaths) > 0 {
		req = req.MultipartFile("photos", photoPaths...)
	}

	return req.
		Expect(t).
		End().Response
}

// получает объявление по id
func HttpGetAdvertisementByID(t *testing.T, id string) *http.Response {
	return apiRunner.GetRunner().
		Create().
		Get(path.AdvertisementPath).
		Query("id", id).
		Expect(t).
		End().Response
}

// удаляет объявление
func HttpDeleteAdvertisement(t *testing.T, token, id string) *http.Response {
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Delete(path.AdvertisementPath).
		Query("id", id).
		Expect(t).
		End().Response
}

// получает фото объявления
func HttpGetAdvertisementPhotos(t *testing.T, token, id string) *http.Response {
	return apiRunner.GetRunner().
		Auth(token).
		Create().
		Get(path.AdvertisementsPath + "/" + id + "/photos").
		Expect(t).
		End().Response
}
