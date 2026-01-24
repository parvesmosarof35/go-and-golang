package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// create note will take a note and create it in the database
// post request
//
//	{
//		"title": "Note 1",
//		"content": "Content 1"
//	}
func createNote(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var note Note
	err := json.NewDecoder(r.Body).Decode(&note)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	note.UserID = userID
	note.CreatedAt = time.Now()
	note.UpdatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := Collection.InsertOne(ctx, note)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	note.ID = result.InsertedID.(primitive.ObjectID)
	json.NewEncoder(w).Encode(note)
}

func getNotes(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := Collection.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var notes []Note
	for cursor.Next(ctx) {
		var note Note
		if err := cursor.Decode(&note); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		notes = append(notes, note)
	}

	json.NewEncoder(w).Encode(notes)
}

func getNote(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/notes/"):]
	if id == "" {
		http.Error(w, "Note ID is required", http.StatusBadRequest)
		return
	}

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var note Note
	err = Collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&note)
	if err != nil {
		http.Error(w, "Note not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(note)
}

func updateNote(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := r.URL.Path[len("/notes/"):]
	if id == "" {
		http.Error(w, "Note ID is required", http.StatusBadRequest)
		return
	}

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	var note Note
	err = json.NewDecoder(r.Body).Decode(&note)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	note.UpdatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Check if note belongs to user
	var existingNote Note
	err = Collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&existingNote)
	if err != nil {
		http.Error(w, "Note not found", http.StatusNotFound)
		return
	}

	if existingNote.UserID != userID {
		http.Error(w, "Unauthorized to update this note", http.StatusForbidden)
		return
	}

	update := bson.M{
		"$set": bson.M{
			"title":     note.Title,
			"content":   note.Content,
			"updatedAt": note.UpdatedAt,
		},
	}

	_, err = Collection.UpdateOne(ctx, bson.M{"_id": objectID, "userId": userID}, update)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	note.ID = objectID
	note.UserID = userID
	json.NewEncoder(w).Encode(note)
}

func deleteNote(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := r.URL.Path[len("/notes/"):]
	if id == "" {
		http.Error(w, "Note ID is required", http.StatusBadRequest)
		return
	}

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Check if note belongs to user
	var existingNote Note
	err = Collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&existingNote)
	if err != nil {
		http.Error(w, "Note not found", http.StatusNotFound)
		return
	}

	if existingNote.UserID != userID {
		http.Error(w, "Unauthorized to delete this note", http.StatusForbidden)
		return
	}

	_, err = Collection.DeleteOne(ctx, bson.M{"_id": objectID, "userId": userID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Note deleted successfully"})
}
