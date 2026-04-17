package notes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *handler {
	return &handler{repo: repo}
}

func (h *handler) CreateNote(c *gin.Context) {
	var req CreateNotRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid json",
		})
		return
	}

	now := time.Now().UTC()

	note := Note{
		ID:        primitive.NewObjectID(),
		Title:     req.Title,
		Content:   req.Content,
		Pinned:    req.Pinned,
		CreatedAt: now,
		UpdatedAt: now,
	}

	created, err := h.repo.Create(c.Request.Context(), note)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create note",
		})

		return
	}

	c.JSON(http.StatusCreated, created)

}

func (h *handler) listNotes(c *gin.Context) {

	notes, err := h.repo.List(c.Request.Context())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch all notes.",
		})
		return

	}

	c.JSON(http.StatusOK, gin.H{
		"notes": notes,
	})

}

func (h *handler) DeleteNoteById(c *gin.Context) {

	idStr := c.Param("id")

	objID, err := primitive.ObjectIDFromHex(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Id",
		})
		return
	}

	deleted, err := h.repo.DeleteById(c.Request.Context(), objID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete the note",
		})
		return
	}

	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Note not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
