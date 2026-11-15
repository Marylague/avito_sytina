package favorites

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"api-tests-template/internal/managers/advertisement"
	advList "api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/auth"
	authModels "api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

type TestSuite struct {
	suite.Suite
	loginData authModels.LoginOkResponse
	photoPath string
}

func TestSuiteRun(t *testing.T) {
	suite.Run(t, &TestSuite{})
}

func (s *TestSuite) SetupSuite() {
	time.Sleep(800 * time.Millisecond) //даем время серверу
	base.SetupSuite()
	base.Precondition("авторизация")
	s.loginData = auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
	s.photoPath = "../../../test_data/photo1.jpg"
	require.FileExists(s.T(), s.photoPath, "нет тестовой фотографии в test_data/photo1.jpg в корне проекта")
}

func (s *TestSuite) TearDownSuite() {
	base.TearDownSuite()
}

// негативные сценарии избранного
func (s *TestSuite) TestFavoritesNegative() {
	time.Sleep(800 * time.Millisecond) //даем время серверу
	// своё объявление → 403
	title := "My ad " + utils.RandomString(6)
	created := advertisement.CreateAdvertisement(s.T(), s.loginData.Token, title, "описание", 100, 1, s.photoPath)
	defer advertisement.DeleteAdvertisement(s.T(), s.loginData.Token, created.Id)

	s.Run("нельзя добавить своё объявление → 403", func() {
		raw := favorites.AddToFavoritesRaw(s.T(), s.loginData.Token, created.Id)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusForbidden, raw.StatusCode)
		assertError(s.T(), raw)
	})

	// несуществующий ad_id → 400
	s.Run("несуществующий ad_id → 400", func() {
		raw := favorites.AddToFavoritesRaw(s.T(), s.loginData.Token, "00000000-0000-0000-0000-000000000000")
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusBadRequest, raw.StatusCode)
		assertError(s.T(), raw)
	})

	// нет токена → 401
	s.Run("без авторизации → 401", func() {
		raw := favorites.AddToFavoritesRaw(s.T(), "", "any-id")
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusUnauthorized, raw.StatusCode)
		assertError(s.T(), raw)
	})
}

// позитивные
func (s *TestSuite) TestFavoritesPositive() {
	time.Sleep(800 * time.Millisecond)                                                               //даем время серверу
	foreignAdID := advList.FindForeignAdvertisementID(s.T(), s.loginData.Token, s.loginData.User.Id) // берем любое чужое объявление

	// чистим если объявление у нас уже в избранном:
	base.Precondition("очищаем избранное от прошлого прогона")
	list := favorites.GetFavoritesList(s.T(), s.loginData.Token)
	for _, item := range list.Items {
		if item.Advertisement.Id == foreignAdID {
			favorites.RemoveFromFavorites(s.T(), s.loginData.Token, foreignAdID)
			break
		}
	}

	base.Precondition("добавляем чужое объявление в избранное")
	fav := favorites.AddToFavorites(s.T(), s.loginData.Token, foreignAdID)
	require.NotEmpty(s.T(), fav.FavoriteId)

	s.Run("объявление появилось в списке избранного", func() {
		list := favorites.GetFavoritesList(s.T(), s.loginData.Token)
		found := false
		for _, item := range list.Items {
			if item.Advertisement.Id == foreignAdID {
				found = true
				break
			}
		}
		require.True(s.T(), found, "объявление должно быть в избранном")
	})

	s.Run("удаляем из избранного", func() {
		time.Sleep(800 * time.Millisecond) //даем время серверу
		favorites.RemoveFromFavorites(s.T(), s.loginData.Token, foreignAdID)

		list := favorites.GetFavoritesList(s.T(), s.loginData.Token)
		for _, item := range list.Items {
			require.NotEqual(s.T(), foreignAdID, item.Advertisement.Id)
		}
	})
	time.Sleep(800 * time.Millisecond) //даем время серверу
}

func assertError(t *testing.T, raw *http.Response) {
	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)

	var errResp models.ErrorResponse
	require.NoError(t, json.Unmarshal(body, &errResp))
	require.NotEmpty(t, errResp.Error)
	require.NotEmpty(t, errResp.Message)
}
