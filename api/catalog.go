package api

import (
	"sort"

	"github.com/gin-gonic/gin"
)

type resourceInfo struct {
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	Searchable []string `json:"searchable"`
}

func mountCatalog(r *gin.Engine) {
	r.GET("/api/_resources", func(c *gin.Context) {
		rm := resourceMap()
		paths := make([]string, 0, len(rm))
		for k := range rm {
			paths = append(paths, k)
		}
		sort.Strings(paths)

		out := make([]resourceInfo, 0, len(paths))
		for _, p := range paths {
			cfg := rm[p]
			out = append(out, resourceInfo{
				Name:       cfg.Name,
				Path:       p,
				Searchable: cfg.Searchable,
			})
		}
		c.JSON(200, out)
	})
}
