package utils

import (
	"fmt"
	"go_api/internal/models"
	"sort"
	"strings"
)

func BuildCacheKey(q models.SearchQuery) string {
	sort.Strings(q.Zones)
	sort.Strings(q.Splits)
	sort.Strings(q.Supercategories)
	return fmt.Sprintf(
		"search:zones=%s:splits=%s:supercats=%s:offset=%d",
		strings.Join(q.Zones, ","),
		strings.Join(q.Splits, ","),
		strings.Join(q.Supercategories, ","),
		q.Offset,
	)
}
