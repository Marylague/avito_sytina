package favorites

import (
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"api-tests-template/internal/assertions"
	"api-tests-template/internal/constants/timedelay"
	"api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/managers/auth"
	authModels "api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/internal/managers/favorites/models"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

type TestSuite struct {
	suite.Suite
	loginData       authModels.LoginOkResponse
	secondLoginData authModels.LoginOkResponse
	photoPath       string
}

func TestSuiteRun(t *testing.T) {
	suite.Run(t, &TestSuite{})
}

func (s *TestSuite) SetupSuite() {
	time.Sleep(timedelay.ServerSettleDelay) //даем время серверу
	base.SetupSuite()
	base.Precondition("авторизация")
	s.loginData = auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
	s.secondLoginData = auth.Login(s.T(), os.Getenv("TEST_LOGIN_SECOND"), os.Getenv("TEST_PASSWORD_SECOND"))
	s.photoPath = "test_data/photo1.jpg"
	require.FileExists(s.T(), s.photoPath, "нет тестовой фотографии в test_data/photo1.jpg в папке теста")
}

func (s *TestSuite) TearDownSuite() {
	base.TearDownSuite()
}

// негативные сценарии избранного
func (s *TestSuite) TestFavoritesNegative() {
	time.Sleep(timedelay.ServerSettleDelay) //даем время серверу
	// своё объявление → 403
	title := "My ad " + utils.RandomString(6)
	created := advertisement.CreateAdvertisement(s.T(), s.loginData.Token, title, "описание", 100, 1, s.photoPath)
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(s.T(), s.loginData.Token, created.Id)
	})

	s.Run("нельзя добавить своё объявление → 403", func() {
		raw := favorites.AddToFavoritesRaw(s.T(), s.loginData.Token, created.Id)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusForbidden, raw.StatusCode, "добавление своего объявления в избранное должно возвращать 403")
		assertions.AssertError(s.T(), raw)
	})

	// заведомо отсутствующий, но валидный по формату UUID
	const nonexistentAdID = "11111111-1111-1111-1111-111111111111"
	s.Run("добавление несуществующего объявления → 404", func() {
		raw := favorites.AddToFavoritesRaw(s.T(), s.loginData.Token, nonexistentAdID)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusNotFound, raw.StatusCode, "добавление несуществующего объявления должно возвращать 404")
		assertions.AssertError(s.T(), raw)
	})

	s.Run("удаление несуществующего объявления из избранного → 404", func() {
		raw := favorites.RemoveFromFavoritesRaw(s.T(), s.loginData.Token, nonexistentAdID)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusNotFound, raw.StatusCode, "удаление несуществующего объявления из избранного должно возвращать 404")
		assertions.AssertError(s.T(), raw)
	})

	// нет токена → 401
	s.Run("без авторизации → 401", func() {
		raw := favorites.AddToFavoritesRaw(s.T(), "", "any-id")
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusUnauthorized, raw.StatusCode, "добавление в избранное без авторизации должно возвращать 401")
		assertions.AssertError(s.T(), raw)
	})

	s.Run("GET /favorites без авторизации → 401", func() {
		raw := favorites.GetFavoritesListRaw(s.T(), "")
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusUnauthorized, raw.StatusCode, "получение избранных без авторизации должно возвращать 401")
		assertions.AssertError(s.T(), raw)
	})

	s.Run("DELETE /favorites/{id} без авторизации → 401", func() {
		raw := favorites.RemoveFromFavoritesRaw(s.T(), "", "any-id")
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusUnauthorized, raw.StatusCode, "удаление из избранных без авторизации должно возвращать 401")
		assertions.AssertError(s.T(), raw)
	})
}

func (s *TestSuite) TestFavoriteRemovedWhenAdvertisementDeleted() {
	// владелец (первый пользователь) создаёт объявление
	created := advertisement.CreateAdvertisement(s.T(), s.loginData.Token,
		"Ad for favorite cascade "+utils.RandomString(6), "описание", 100, 1, s.photoPath)

	// второй пользователь добавляет в избранное
	fav := favorites.AddToFavorites(s.T(), s.secondLoginData.Token, created.Id)
	require.NotEmpty(s.T(), fav.FavoriteId, "Ответ на добавление в избранное должен содержать favoriteId")

	// проверяем, что оно в избранном второго
	list := favorites.GetFavoritesList(s.T(), s.secondLoginData.Token)
	require.True(s.T(), containsFavorite(list, created.Id),
		"объявление %s должно быть в избранном второго пользователя до удаления", created.Id)

	// владелец удаляет объявление
	advertisement.DeleteAdvertisement(s.T(), s.loginData.Token, created.Id)

	// проверяем, что его больше нет в избранном второго
	listAfter := favorites.GetFavoritesList(s.T(), s.secondLoginData.Token)
	require.False(s.T(), containsFavorite(listAfter, created.Id),
		"после удаления объявления %s оно не должно оставаться в избранном", created.Id)
}

// позитивные
func (s *TestSuite) TestFavoritesPositive() {
	time.Sleep(timedelay.ServerSettleDelay) //даем время серверу
	// второй пользователь создаёт объявление — оно «чужое» для первого
	foreign := advertisement.CreateAdvertisement(s.T(), s.secondLoginData.Token,
		"Foreign ad "+utils.RandomString(6), "описание", 100, 1, s.photoPath)
	s.T().Cleanup(func() {
		advertisement.DeleteAdvertisement(s.T(), s.secondLoginData.Token, foreign.Id)
	})

	// первый добавляет в избранное
	fav := favorites.AddToFavorites(s.T(), s.loginData.Token, foreign.Id)
	require.NotEmpty(s.T(), fav.FavoriteId, "Ответ на добавление в избранное должен содержать favoriteId")

	s.Run("объявление появилось в списке избранного", func() {
		list := favorites.GetFavoritesList(s.T(), s.loginData.Token)
		require.True(s.T(), containsFavorite(list, foreign.Id),
			"объявление %s должно быть в избранном", foreign.Id)
	})

	s.Run("удаляем из избранного", func() {
		raw := favorites.RemoveFromFavoritesRaw(s.T(), s.loginData.Token, foreign.Id)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusNoContent, raw.StatusCode,
			"удаление из избранного должно возвращать 204")
		list := favorites.GetFavoritesList(s.T(), s.loginData.Token)
		require.False(s.T(), containsFavorite(list, foreign.Id),
			"объявление %s не должно оставаться в избранном после удаления", foreign.Id)
	})
	time.Sleep(timedelay.ServerSettleDelay) //даем время серверу
}

// проверяет, есть ли объявление с заданным id в списке избранного
func containsFavorite(list models.FavoriteListResponse, adID string) bool {
	for _, item := range list.Items {
		if item.Advertisement.Id == adID {
			return true
		}
	}
	return false
}
