package note

import (
	"encoding/json"
	"net/http"
	"strings"

	"note-app/internal/database"
	"note-app/internal/middleware"
	"note-app/pkg/models"
	"note-app/pkg/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetNotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ctx, cancel := utils.GetContext(10)
	defer cancel()

	cursor, err := database.NotesCollection.Find(ctx, map[string]interface{}{})
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch notes")
		return
	}
	defer cursor.Close(ctx)

	var notes []models.Note
	for cursor.Next(ctx) {
		var note models.Note
		if err := cursor.Decode(&note); err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to decode note")
			return
		}
		notes = append(notes, note)
	}

	utils.SendSuccess(w, http.StatusOK, notes, "Notes retrieved successfully")
}

func HandleNote(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract note ID from URL
	id := strings.TrimPrefix(r.URL.Path, "/notes/")
	if id == "" {
		utils.SendError(w, http.StatusBadRequest, "Note ID is required")
		return
	}

	switch r.Method {
	case http.MethodGet:
		getNote(w, r, id)
	case http.MethodPut:
		updateNote(w, r, id)
	case http.MethodDelete:
		deleteNote(w, r, id)
	default:
		utils.SendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func getNote(w http.ResponseWriter, r *http.Request, id string) {
	ctx, cancel := utils.GetContext(10)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid note ID")
		return
	}

	var note models.Note
	err = database.NotesCollection.FindOne(ctx, map[string]interface{}{"_id": objectID}).Decode(&note)
	if err != nil {
		utils.SendError(w, http.StatusNotFound, "Note not found")
		return
	}

	utils.SendSuccess(w, http.StatusOK, note, "Note retrieved successfully")
}

func CreateNote(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	note := models.Note{
		Title:     req.Title,
		Content:   req.Content,
		UserID:    userID,
		CreatedAt: utils.GetCurrentTime(),
		UpdatedAt: utils.GetCurrentTime(),
	}

	ctx, cancel := utils.GetContext(10)
	defer cancel()

	result, err := database.NotesCollection.InsertOne(ctx, note)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to create note")
		return
	}

	note.ID = result.InsertedID.(utils.ObjectID)
	utils.SendSuccess(w, http.StatusCreated, note, "Note created successfully")
}

func updateNote(w http.ResponseWriter, r *http.Request, id string) {
	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid note ID")
		return
	}

	var req models.UpdateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx, cancel := utils.GetContext(10)
	defer cancel()

	// Check if note belongs to user
	var existingNote models.Note
	err = database.NotesCollection.FindOne(ctx, map[string]interface{}{"_id": objectID}).Decode(&existingNote)
	if err != nil {
		utils.SendError(w, http.StatusNotFound, "Note not found")
		return
	}

	if existingNote.UserID != userID {
		utils.SendError(w, http.StatusForbidden, "Unauthorized to update this note")
		return
	}

	update := map[string]interface{}{
		"$set": map[string]interface{}{
			"title":     req.Title,
			"content":   req.Content,
			"updatedAt": utils.GetCurrentTime(),
		},
	}

	_, err = database.NotesCollection.UpdateOne(ctx, map[string]interface{}{"_id": objectID, "userId": userID}, update)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to update note")
		return
	}

	// Return updated note
	existingNote.Title = req.Title
	existingNote.Content = req.Content
	existingNote.UpdatedAt = utils.GetCurrentTime()

	utils.SendSuccess(w, http.StatusOK, existingNote, "Note updated successfully")
}

func deleteNote(w http.ResponseWriter, r *http.Request, id string) {
	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid note ID")
		return
	}

	ctx, cancel := utils.GetContext(10)
	defer cancel()

	// Check if note belongs to user
	var existingNote models.Note
	err = database.NotesCollection.FindOne(ctx, map[string]interface{}{"_id": objectID}).Decode(&existingNote)
	if err != nil {
		utils.SendError(w, http.StatusNotFound, "Note not found")
		return
	}

	if existingNote.UserID != userID {
		utils.SendError(w, http.StatusForbidden, "Unauthorized to delete this note")
		return
	}

	_, err = database.NotesCollection.DeleteOne(ctx, map[string]interface{}{"_id": objectID, "userId": userID})
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to delete note")
		return
	}

	utils.SendSuccess(w, http.StatusOK, nil, "Note deleted successfully")
}
