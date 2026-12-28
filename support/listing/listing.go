package listing

import (
	"slices"
	"strconv"
	"strings"

	"github.com/cape-ui/laravel-go/datagrid"
)

var PageSizes = []int{30, 50, 100}

var Unsorted = datagrid.Listing{PerPage: PageSizes, DefaultPerPage: PageSizes[0]}

func SortedBy(column string, others ...string) datagrid.Listing {
	listing := Unsorted
	listing.Sort = column
	listing.Sortable = append([]string{column}, others...)

	return listing
}

func Allowed(value string, options []string, fallback string) string {
	if slices.Contains(options, value) {
		return value
	}

	return fallback
}

func OneOf[V ~string](value string, options []V) V {
	if slices.Contains(options, V(value)) {
		return V(value)
	}

	return ""
}

func PositiveNumber(value string) int {
	number, _ := strconv.Atoi(value)

	return max(0, number)
}

func Contains(term string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(term) + "%"
}

type Option[V ~string] struct {
	Value V      `json:"value"`
	Label string `json:"label"`
}

type labelled interface {
	~string
	Label() string
}

func Options[V labelled](values []V) []Option[V] {
	options := make([]Option[V], 0, len(values))
	for _, value := range values {
		options = append(options, Option[V]{Value: value, Label: value.Label()})
	}

	return options
}
