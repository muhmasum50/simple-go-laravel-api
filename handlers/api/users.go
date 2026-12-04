package users

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"net/http"
	"app/models"
	"app/response"
)

func Index(r *web.Request) *web.Response {
	list, err := model.Query[models.User]().Get(r)
	if err != nil {
		return response.Error(500, "Internal server error", "Server error")
	}
	return response.OK(list, "Success")
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return response.Error(http.StatusBadRequest, "Invalid id", "Bad request")
	}

	user, err := model.Find[models.User](r, int64(id))
	if err != nil {
		return response.Error(http.StatusNotFound, "User not found", "Not found")
	}

	return response.OK(user, "Success")
}