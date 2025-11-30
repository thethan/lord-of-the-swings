package auth

// ctxKey is a private type to avoid key collisions in context.
type ctxKey string

const userIDKey ctxKey = "userID"
