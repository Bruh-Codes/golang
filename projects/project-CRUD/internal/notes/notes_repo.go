package notes

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repo struct {
	call *mongo.Collection
}

func NewRepo(db *mongo.Database) *Repo {
	return &Repo{
		call: db.Collection("notes"),
	}
}

func (r *Repo) Create(ctx context.Context, note Note) (Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	_, err := r.call.InsertOne(opCtx, note)

	if err != nil {
		return Note{}, fmt.Errorf("Failed to create note")
	}

	return note, nil
}

func (r *Repo) List(ctx context.Context) ([]Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{} //Match all docs
	cursor, err := r.call.Find(opCtx, filter)

	if err != nil {
		return nil, fmt.Errorf("find notes failed: %w", err)

	}

	//cursor must be closed after the use
	//avoid leaks
	defer cursor.Close(opCtx)

	var notes []Note

	if err := cursor.All(opCtx, &notes); err != nil {
		return nil, fmt.Errorf("decode notes failed: %w ", err)
	}

	return notes, nil

}

func (r *Repo) GetByID(ctx context.Context, id primitive.ObjectID) (Note, error) {

	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	filter := bson.M{"_id": id}

	var note Note

	err := r.call.FindOne(opCtx, filter, options.FindOne()).Decode(&note)

	if err != nil {
		return Note{}, fmt.Errorf("find note by id failed: %w", err)

	}

	return note, nil

}

func (h *handler) GetNoteByID(c *gin.Context) {
	idStr := c.Param("id")

	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid ID",
		})
		return

	}

	note, err := h.repo.GetByID(c.Request.Context(), objID)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Note not found for that given ID",
			})

			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch note",
		})
		return
	}

	c.JSON(http.StatusOK, note)

}

func (r *Repo) UpdateById(ctx context.Context, id primitive.ObjectID, req UpdateNoteRequest) (Note, error) {

	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	filter := bson.M{"_id": id}

	update := bson.M{
		"$set": bson.M{
			"title":     req.Title,
			"content":   req.Content,
			"Pinned":    req.Pinned,
			"UpdatedAt": time.Now().UTC(),
		},
	}
	after := options.After

	opts := options.FindOneAndUpdateOptions{
		ReturnDocument: &after,
	}

	var updated Note

	err := r.call.FindOneAndUpdate(opCtx, filter, update, &opts).Decode(&updated)

	if err != nil {
		return Note{}, fmt.Errorf("Update note failed: %w", err)
	}

	return updated, nil
}

func (h *handler) updateNoteById(c *gin.Context) {
	isStr := c.Param("id")

	objID, err := primitive.ObjectIDFromHex(isStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid ID",
		})
		return
	}

	var req UpdateNoteRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid json format",
		})
		return
	}

	updated, err := h.repo.UpdateById(c.Request.Context(), objID, req)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Note not found for that given ID",
			})

			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch note",
		})
		return
	}

	c.JSON(http.StatusOK, updated)

}

func (r *Repo) DeleteById(ctx context.Context, Id primitive.ObjectID) (bool, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": Id}

	res, err := r.call.DeleteOne(opCtx, filter)

	if err != nil {
		return false, fmt.Errorf("Failed to delete the given note: %w", err)
	}
	if res.DeletedCount == 0 {
		return false, nil
	}

	return true, nil

}
