package middlewares

import (
	"AuthInGo/dto"
	"AuthInGo/utils"
	"context"
	"net/http"
)

func CreatePermissionRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.CreatePermissionRequestDTO

		// read and decode the json body into the payload
		err := utils.ReadJsonRequest(r, &payload)
		if err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid request payload", err)
			return
		}

		// validate the payload using the Validator instance
		payloadErr := utils.Validator.Struct(payload)
		if payloadErr != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid request payload", payloadErr)
			return
		}

		// if the payload is valid, set the payload to the request context
		ctx := r.Context()
		ctx = context.WithValue(ctx, "payload", payload)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

func UpdatePermissionRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.UpdatePermissionRequestDTO

		// read and decode the json body into the payload
		err := utils.ReadJsonRequest(r, &payload)
		if err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid request payload", err)
			return
		}

		// validate the payload using the Validator instance
		payloadErr := utils.Validator.Struct(payload)
		if payloadErr != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid request payload", payloadErr)
			return
		}

		// if the payload is valid, set the payload to the request context
		ctx := r.Context()
		ctx = context.WithValue(ctx, "payload", payload)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}
