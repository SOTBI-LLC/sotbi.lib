package filtering

import (
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// ValidateQueryModels проверяет модели фильтра и сортировки из запроса.
func ValidateQueryModels(params url.Values) error {
	if err := ValidateFilterModel(params.Get("filterModel")); err != nil {
		return err
	}

	return ValidateSortModel(params.Get("sortModel"))
}

const (
	dateFilter  = "date"
	rangeFilter = "inRange"
)

var (
	queryColumn = regexp.MustCompile(`^(?:[a-z_][a-z0-9_]*[.])?[a-z_][a-z0-9_]*$`)
	ErrFilter   = errors.New("invalid filter model")
	ErrSort     = errors.New("invalid sort model")
)

// ValidateFilterModel проверяет поля и значения перед построением SQL.
func ValidateFilterModel(raw string) error {
	if raw == "" {
		return nil
	}

	filters, err := ParseJSONToFilterModel(raw)
	if err != nil {
		return ErrFilter
	}

	for column, filter := range filters {
		if !queryColumn.MatchString(column) || !validFilter(filter) {
			return ErrFilter
		}
	}

	return nil
}

// ValidateSortModel проверяет имена столбцов и направления сортировки.
func ValidateSortModel(raw string) error {
	if raw == "" {
		return nil
	}

	var sorts SortModel
	if err := json.Unmarshal([]byte(raw), &sorts); err != nil {
		return ErrSort
	}

	for _, sort := range sorts {
		if !ValidSort(sort["colId"], sort["sort"]) {
			return ErrSort
		}
	}

	return nil
}

// ValidSort проверяет отдельное правило сортировки.
func ValidSort(column, direction string) bool {
	return ValidColumn(column) &&
		(strings.EqualFold(direction, "asc") || strings.EqualFold(direction, "desc"))
}

// ValidColumn проверяет простое или квалифицированное имя столбца.
func ValidColumn(column string) bool {
	return queryColumn.MatchString(column)
}

func validFilter(filter Filter) bool {
	if filter.IsEmpty() {
		return true
	}

	if filter.FilterType == nil {
		return false
	}

	kind := *filter.FilterType
	if kind == "set" {
		return true
	}

	if filter.Operator == nil || *filter.Operator == "" {
		return validFilterValue(kind, filter)
	}

	if (*filter.Operator != "AND" && *filter.Operator != "OR") ||
		(kind != "text" && kind != dateFilter) || filter.Condition1 == nil || filter.Condition2 == nil {
		return false
	}

	first, second := filter.Condition1.Filter, filter.Condition2.Filter
	if !validFilterValue(kind, first) || !validFilterValue(kind, second) {
		return false
	}

	return kind != dateFilter || (*first.Type == rangeFilter) == (*second.Type == rangeFilter)
}

func validFilterValue(kind string, filter Filter) bool {
	if filter.Type == nil {
		return false
	}

	switch kind {
	case "text":
		if filter.Filter == nil {
			return false
		}
		_, ok := (*filter.Filter).(string)

		return ok
	case "number":
		return *filter.Type != rangeFilter && filter.Filter != nil
	case dateFilter:
		return filter.DateFrom != nil && len(*filter.DateFrom) >= 10 &&
			(*filter.Type != rangeFilter || filter.DateTo != nil && len(*filter.DateTo) >= 10)
	default:
		return false
	}
}
