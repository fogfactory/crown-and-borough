// Package modelstest holds helpers that build model values for tests.
package modelstest

import "github.com/fogfactory/crown-and-borough/internal/models"

// PlainBorders builds the borders of a territory whose neighbors are all
// across plain borders.
func PlainBorders(ids ...models.TerritoryID) []models.Border {
	borders := make([]models.Border, len(ids))
	for index, id := range ids {
		borders[index] = models.Border{ID: id, Kind: models.BorderNone}
	}
	return borders
}
