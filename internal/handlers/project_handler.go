package handlers

import "net/http"

func ProjectHandler(
	listProjects func(r *http.Request) (any, error),
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		projects, err := listProjects(r)

		if err != nil {
			WriteERPNextError(w, err)
			return
		}

		WriteJSON(w, http.StatusOK, projects)
	}
}