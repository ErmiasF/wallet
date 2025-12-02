package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// SortField represents a single sort instruction.
type SortField struct {
	Field     string // field name
	Direction string // "asc" or "desc"
}

// FilterParams is a generic container for parsed query parameters.
type FilterParams struct {
	Filter     map[string]map[string]any // field -> operator -> value
	Projection []string                  // fields to include
	Search     string                    // full text search term
	Sort       []SortField
	Page       int64
	Limit      int64
}

type contextKey string

const QueryParamsKey = contextKey("queryParams")

func ParseAdvancedQuery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		filter := map[string]map[string]any{}
		projection := []string{}
		sortFields := []SortField{}
		page := int64(1)
		limit := int64(10)
		search := ""

		// List of known filter fields that can be used as simple query parameters
		knownFilterFields := map[string]bool{
			"kyc_status": true,
			"type":       true,
			"level":      true,
			"country":    true,
		}

		// List of allowed sort fields
		allowedSortFields := map[string]bool{
			"first_name": true,
			"last_name":  true,
			"email":      true,
			"username":   true,
			"kyc_status": true,
			"created_at": true,
		}

		// 1. Filtering
		for key, vals := range q {
			value := vals[0]

			// Skip reserved query parameters
			if key == "page" || key == "limit" || key == "search" || key == "sort" || key == "sort_by" || key == "sort_order" || key == "fields" || key == "filter" {
				continue
			}

			// Handle advanced filter syntax: field[operator]=value
			if strings.Contains(key, "[") && strings.Contains(key, "]") {
				field := key[:strings.Index(key, "[")]
				op := key[strings.Index(key, "[")+1 : strings.Index(key, "]")]

				if _, exists := filter[field]; !exists {
					filter[field] = map[string]any{}
				}

				switch op {
				case "eq":
					filter[field]["eq"] = value
				case "between":
					parts := strings.Split(value, ",")
					if len(parts) == 2 {
						if min, err := strconv.ParseFloat(parts[0], 64); err == nil {
							filter[field]["gte"] = min
						}
						if max, err := strconv.ParseFloat(parts[1], 64); err == nil {
							filter[field]["lte"] = max
						}
					}
				case "in":
					filter[field]["in"] = strings.Split(value, ",")
				case "or":
					filter[field]["or"] = strings.Split(value, ",")
				case "and":
					filter[field]["and"] = strings.Split(value, ",")
				}
			} else if knownFilterFields[key] {
				// Handle simple query parameters for known filter fields (treat as equality)
				if _, exists := filter[key]; !exists {
					filter[key] = map[string]any{}
				}
				filter[key]["eq"] = value
			}

			if key == "filter" {
				pa := strings.Split(value, "=")
				parts := strings.Split(pa[1], ",")

				f := "target_amount"

				if _, ok := filter[f]; !ok {
					filter[f] = make(map[string]any)
				}

				if len(parts) == 2 {
					if taMin, err := strconv.ParseFloat(parts[0], 64); err == nil {
						filter[f]["gte"] = taMin
					}
					if taMax, err := strconv.ParseFloat(parts[1], 64); err == nil {
						filter[f]["lte"] = taMax
					}
				}
			}
		}

		// 2. Projection
		if fields := q.Get("fields"); fields != "" {
			projection = append(projection, strings.Split(fields, ",")...)
		}

		// 3. Full-text search
		if s := q.Get("search"); s != "" {
			search = s
		}

		// 4. Sorting: Support both ?sort=-name,created_at and ?sort_by=name&sort_order=desc
		// Priority: sort_by/sort_order > sort parameter
		sortBy := q.Get("sort_by")
		sortOrder := strings.ToLower(q.Get("sort_order"))

		if sortBy != "" {
			// Validate sort field
			if allowedSortFields[sortBy] {
				// Validate and normalize sort order
				if sortOrder == "" {
					sortOrder = "desc" // Default to desc
				} else if sortOrder != "asc" && sortOrder != "desc" {
					sortOrder = "desc" // Default to desc if invalid
				}
				sortFields = append(sortFields, SortField{Field: sortBy, Direction: sortOrder})
			}
		} else if sortStr := q.Get("sort"); sortStr != "" {
			// Support legacy sort format: ?sort=-name,created_at
			for _, field := range strings.Split(sortStr, ",") {
				field = strings.TrimSpace(field)
				dir := "asc"
				if strings.HasPrefix(field, "-") {
					dir = "desc"
					field = field[1:]
				}
				// Validate sort field
				if allowedSortFields[field] {
					sortFields = append(sortFields, SortField{Field: field, Direction: dir})
				}
			}
		}

		// Default sorting if no sort specified
		if len(sortFields) == 0 {
			sortFields = append(sortFields, SortField{Field: "created_at", Direction: "desc"})
		}

		// 5. Pagination
		if p := q.Get("page"); p != "" {
			if parsed, err := strconv.ParseInt(p, 10, 64); err == nil && parsed > 0 {
				page = parsed
			}
		}
		if l := q.Get("limit"); l != "" {
			if parsed, err := strconv.ParseInt(l, 10, 64); err == nil && parsed > 0 {
				limit = parsed
			}
		}

		// Store in context
		qp := FilterParams{
			Filter:     filter,
			Projection: projection,
			Search:     search,
			Sort:       sortFields,
			Page:       page,
			Limit:      limit,
		}

		ctx := context.WithValue(r.Context(), QueryParamsKey, qp)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func NewPaginatedResponse[I any](
	items []I,
	params FilterParams,
	total int64,
) *PaginatedResponse {
	return &PaginatedResponse{
		Items: items,
		Pagination: Pagination{
			Page:       params.Page,
			PageSize:   params.Limit,
			TotalItems: total,
		},
	}
}

type PaginatedResponse struct {
	Items      any        `json:"items"`
	Pagination Pagination `json:"pagination"`
}

type Pagination struct {
	Page       int64 `json:"page"`
	PageSize   int64 `json:"page_size"`
	TotalItems int64 `json:"total_items"`
}

// GetQueryInt32 extracts a query param as int32 with a default fallback
func GetQueryInt32(r *http.Request, key string, defaultVal int32) int32 {
	valStr := r.URL.Query().Get(key)
	if valStr == "" {
		return defaultVal
	}

	val, err := strconv.Atoi(valStr)
	if err != nil || val < 1 {
		return defaultVal
	}

	return int32(val)
}
