package assertions

import (
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/managers/advertisements/models"
)

// проверяет, что в списке есть объявление с точным title
func ContainsAdvertisementByTitle(t *testing.T, items []models.Advertisement, title string) {
	t.Helper()
	found := false
	for _, item := range items {
		if item.Title == title {
			found = true
			break
		}
	}
	require.True(t, found, "объявление с title=%q не найдено в результатах поиска", title)
}
