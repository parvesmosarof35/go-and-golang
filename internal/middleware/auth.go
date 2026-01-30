package middleware

import (
	"context"
	"net/http"
	"strings"

	"note-app/pkg/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

var jwtManager *utils.JWTManager

func SetJWTManager(manager *utils.JWTManager) {
	jwtManager = manager
}

func Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if JWT manager is initialized
		if jwtManager == nil {
			utils.SendError(w, http.StatusInternalServerError, "Authentication service not available")
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.SendError(w, http.StatusUnauthorized, "Authorization header required")
			return
		}

		// Extract token more robustly
		tokenString := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			utils.SendError(w, http.StatusUnauthorized, "Invalid authorization header format. Use 'Bearer <token>'")
			return
		}

		if tokenString == "" {
			utils.SendError(w, http.StatusUnauthorized, "Token is required")
			return
		}

		claims, err := jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			utils.SendError(w, http.StatusUnauthorized, "Invalid token: "+err.Error())
			return
		}

		// Convert userID string to ObjectID
		userID, err := primitive.ObjectIDFromHex(claims.UserID)
		if err != nil {
			utils.SendError(w, http.StatusUnauthorized, "Invalid user ID in token")
			return
		}

		// Add user context to request
		ctx := context.WithValue(r.Context(), "userID", userID)
		ctx = context.WithValue(ctx, "userEmail", claims.Email)

		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func GetUserIDFromContext(r *http.Request) (utils.ObjectID, bool) {
	userID, ok := r.Context().Value("userID").(utils.ObjectID)
	return userID, ok
}

func GetUserEmailFromContext(r *http.Request) (string, bool) {
	email, ok := r.Context().Value("userEmail").(string)
	return email, ok
}
