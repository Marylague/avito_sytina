package advertisementCreate

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"api-tests-template/internal/managers/advertisement"
	advList "api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/auth"
	authModels "api-tests-template/internal/managers/auth/models"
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
	base.SetupSuite()
	base.Precondition("авторизация")
	s.loginData = auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))

	// путь к тестовой фотографии
	s.photoPath = "../../../test_data/photo1.jpg"
	require.FileExists(s.T(), s.photoPath, "нет тестовой фотографии в test_data/photo1.jpg в корне проекта")
}

func (s *TestSuite) TearDownSuite() {
	base.TearDownSuite()
}

// позитивный: создаём объявление со всеми параметрами
func (s *TestSuite) TestCreateAdvertisementPositive() {
	time.Sleep(800 * time.Millisecond) //даем время серверу
	title := "Тест объявление " + utils.RandomString(8)
	description := "Описание тестового объявления " + utils.RandomString(20)
	price := 1500.50
	quantity := 3

	base.Precondition("создаём объявление")
	created := advertisement.CreateAdvertisement(s.T(), s.loginData.Token, title, description, price, quantity, s.photoPath)
	time.Sleep(800 * time.Millisecond) // ждем чтобы сервер в себя пришел, перед тем как делать проверки

	s.Run("проверяем GET /advertisement по id", func() {
		got := advertisement.GetAdvertisementByID(s.T(), created.Id)
		require.Equal(s.T(), title, got.Title)
		require.Equal(s.T(), description, got.Description)
		require.Equal(s.T(), price, got.Price)
		require.Equal(s.T(), quantity, got.Quantity)
		require.Equal(s.T(), s.loginData.User.Id, got.UserId)
		require.NotEmpty(s.T(), got.Photos)
	})

	s.Run("объявление находится в поиске по полному title", func() {
		list := advList.GetAdvertisementsList(s.T(), s.loginData.Token, title)
		found := false
		for _, item := range list.Items {
			if item.Id == created.Id {
				found = true
				break
			}
		}
		require.True(s.T(), found, "созданное объявление должно находиться в поиске")
	})

	s.Run("фото доступны через GET /advertisements/{id}/photos", func() {
		photos := advertisement.GetPhotos(s.T(), s.loginData.Token, created.Id)
		require.NotEmpty(s.T(), photos)
		require.NotEmpty(s.T(), photos[0].Url)
	})

	// чистимся
	advertisement.DeleteAdvertisement(s.T(), s.loginData.Token, created.Id)
	time.Sleep(800 * time.Millisecond) //даем время серверу
}

// негативные сценарии создания
func (s *TestSuite) TestCreateAdvertisementNegative() {
	time.Sleep(800 * time.Millisecond) //даем время серверу
	s.Run("пустой title → 400", func() {
		raw := advertisement.CreateAdvertisementRaw(s.T(), s.loginData.Token, "", "описание", 100, 1, s.photoPath)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusBadRequest, raw.StatusCode)
		assertErrorBody(s.T(), raw)
	})

	s.Run("отрицательная цена → 400", func() {
		raw := advertisement.CreateAdvertisementRaw(s.T(), s.loginData.Token, "title", "описание", -10, 1, s.photoPath)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusBadRequest, raw.StatusCode)
		assertErrorBody(s.T(), raw)
	})

	s.Run("слишком длинный title → 400", func() {
		longTitle := strings.Repeat("a", 300)
		raw := advertisement.CreateAdvertisementRaw(s.T(), s.loginData.Token, longTitle, "описание", 100, 1, s.photoPath)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusBadRequest, raw.StatusCode)
		assertErrorBody(s.T(), raw)
	})

	s.Run("без авторизации → 401", func() {
		raw := advertisement.CreateAdvertisementRaw(s.T(), "", "title", "описание", 100, 1, s.photoPath)
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusUnauthorized, raw.StatusCode)
		assertErrorBody(s.T(), raw)
	})

	s.Run("без фото → 400", func() {
		raw := advertisement.CreateAdvertisementRaw(s.T(), s.loginData.Token, "title", "описание", 100, 1) // без photoPaths
		defer raw.Body.Close()
		require.Equal(s.T(), http.StatusBadRequest, raw.StatusCode)
		assertErrorBody(s.T(), raw)
	})
	time.Sleep(800 * time.Millisecond) //даем время серверу
}

func assertErrorBody(t *testing.T, raw *http.Response) {
	body, err := io.ReadAll(raw.Body)
	require.NoError(t, err)
	var errResp models.ErrorResponse
	require.NoError(t, json.Unmarshal(body, &errResp))
	require.NotEmpty(t, errResp.Error)
	require.NotEmpty(t, errResp.Message)
}
