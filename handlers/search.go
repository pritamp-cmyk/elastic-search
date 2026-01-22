package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/gin-gonic/gin"
)

func SearchProducts(es *elasticsearch.Client) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Query params
		q := c.Query("q")
		brand := c.Query("brand")
		category := c.Query("category")
		inStock := c.Query("in_stock")
		minPrice := c.Query("min_price")
		maxPrice := c.Query("max_price")

		sortField := c.DefaultQuery("sort", "price")
		order := c.DefaultQuery("order", "asc")

		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
		from := (page - 1) * limit

		boolQuery := map[string]interface{}{
			"must":   []interface{}{},
			"filter": []interface{}{},
		}

		// 🔍 Full-text search
		if q != "" {
			boolQuery["must"] = append(
				boolQuery["must"].([]interface{}),
				map[string]interface{}{
					"multi_match": map[string]interface{}{
						"query":  q,
						"fields": []string{"name", "description"},
					},
				},
			)
		}

		// 🎯 Filters
		if brand != "" {
			boolQuery["filter"] = append(boolQuery["filter"].([]interface{}),
				map[string]interface{}{
					"term": map[string]interface{}{
						"brand": brand,
					},
				})
		}

		if category != "" {
			boolQuery["filter"] = append(boolQuery["filter"].([]interface{}),
				map[string]interface{}{
					"term": map[string]interface{}{
						"category": category,
					},
				})
		}

		if inStock != "" {
			boolQuery["filter"] = append(boolQuery["filter"].([]interface{}),
				map[string]interface{}{
					"term": map[string]interface{}{
						"in_stock": inStock == "true",
					},
				})
		}

		if minPrice != "" || maxPrice != "" {
			priceRange := map[string]interface{}{}
			if minPrice != "" {
				priceRange["gte"] = minPrice
			}
			if maxPrice != "" {
				priceRange["lte"] = maxPrice
			}

			boolQuery["filter"] = append(boolQuery["filter"].([]interface{}),
				map[string]interface{}{
					"range": map[string]interface{}{
						"price": priceRange,
					},
				})
		}

		searchBody := map[string]interface{}{
			"from": from,
			"size": limit,
			"query": map[string]interface{}{
				"bool": boolQuery,
			},
			"sort": []interface{}{
				map[string]interface{}{
					sortField: map[string]interface{}{
						"order": order,
					},
				},
			},
		}

		var buf bytes.Buffer
		json.NewEncoder(&buf).Encode(searchBody)

		res, err := es.Search(
			es.Search.WithContext(context.Background()),
			es.Search.WithIndex("products"),
			es.Search.WithBody(&buf),
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer res.Body.Close()

		var result map[string]interface{}
		json.NewDecoder(res.Body).Decode(&result)

		c.JSON(http.StatusOK, result)
	}
}
