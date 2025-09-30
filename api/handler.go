package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/DanielFillol/patinhas/ui"
	"github.com/gin-gonic/gin"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var DB *gorm.DB

const DOOR = ":8080"

func NewRouter(db *gorm.DB) *gin.Engine {
	DB = db
	r := gin.Default()

	_ = r.SetTrustedProxies(nil)
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	resources := resourceMap()
	for res, cfg := range resources {
		group := r.Group("/api/" + res)

		// LIST
		group.GET("", func(cfg resConfig) gin.HandlerFunc {
			return func(c *gin.Context) {
				page, size := asInt(c.Query("page"), 1), asInt(c.Query("size"), 20)
				sort := c.Query("sort")
				q := c.Query("q")

				items := cfg.SlicePtr()
				tx := DB.Model(cfg.ZeroPtr()).
					Where("deleted_at IS NULL")

				if q != "" && len(cfg.Searchable) > 0 {
					like := "%" + strings.ToLower(q) + "%"
					// apply OR on searchable columns
					for i, col := range cfg.Searchable {
						cond := fmt.Sprintf("LOWER(%s) LIKE ?", col)
						if i == 0 {
							tx = tx.Where(cond, like)
						} else {
							tx = tx.Or(cond, like)
						}
					}
				}
				if sort != "" {
					tx = tx.Order(clause.OrderByColumn{Column: clause.Column{Name: sortCol(sort)}, Desc: isDesc(sort)})
				}
				if err := tx.Offset((page - 1) * size).Limit(size).Find(items).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusOK, items)
			}
		}(cfg))

		// CREATE
		group.POST("", func(cfg resConfig) gin.HandlerFunc {
			return func(c *gin.Context) {
				obj := cfg.ZeroPtr()
				if err := c.ShouldBindJSON(obj); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				if err := DB.Create(obj).Error; err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusCreated, obj)
			}
		}(cfg))

		// DETAIL
		group.GET("/:id", func(cfg resConfig) gin.HandlerFunc {
			return func(c *gin.Context) {
				id, err := parseUUID(c.Param("id"))
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
					return
				}
				obj := cfg.ZeroPtr()
				if err := DB.Where("id = ? AND deleted_at IS NULL", id).First(obj).Error; err != nil {
					c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
					return
				}
				c.JSON(http.StatusOK, obj)
			}
		}(cfg))

		// UPDATE
		group.PUT("/:id", func(cfg resConfig) gin.HandlerFunc {
			return func(c *gin.Context) {
				id, err := parseUUID(c.Param("id"))
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
					return
				}
				cur := cfg.ZeroPtr()
				if err := DB.Where("id = ? AND deleted_at IS NULL", id).First(cur).Error; err != nil {
					c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
					return
				}
				if err := c.ShouldBindJSON(cur); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				setID(cur, id)
				if err := DB.Save(cur).Error; err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusOK, cur)
			}
		}(cfg))

		// DELETE (soft)
		group.DELETE("/:id", func(cfg resConfig) gin.HandlerFunc {
			return func(c *gin.Context) {
				id, err := parseUUID(c.Param("id"))
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
					return
				}
				obj := cfg.ZeroPtr()
				if err := DB.Where("id = ? AND deleted_at IS NULL", id).First(obj).Error; err != nil {
					c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
					return
				}
				if err := DB.Delete(obj).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				c.Status(http.StatusNoContent)
			}
		}(cfg))

		// RESTORE
		group.POST("/:id/restore", func(cfg resConfig) gin.HandlerFunc {
			return func(c *gin.Context) {
				id, err := parseUUID(c.Param("id"))
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
					return
				}
				obj := cfg.ZeroPtr()
				if err := DB.Unscoped().Where("id = ?", id).First(obj).Error; err != nil {
					c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
					return
				}
				if err := DB.Model(obj).Unscoped().Update("deleted_at", nil).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				c.JSON(http.StatusOK, obj)
			}
		}(cfg))
	}

	mountCatalog(r)
	ui.Mount(r)

	return r
}

func HandleRequests() error {
	r := NewRouter(DB)
	if err := r.Run(DOOR); err != nil {
		return fmt.Errorf("error starting server: %w", err)
	}
	return nil
}
