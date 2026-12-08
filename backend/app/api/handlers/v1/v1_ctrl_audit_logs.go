package v1

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/hay-kot/httpkit/server"
	"github.com/rs/zerolog/log"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
)

type AuditLogPage struct {
	Items      []repo.AuditLogEntry `json:"items"`
	Page       int                  `json:"page"`
	PageSize   int                  `json:"pageSize"`
	Total      int                  `json:"total"`
	TotalPages int                  `json:"totalPages"`
}

// HandleAuditLogsGetAll returns one page of the complete journal.
func (ctrl *V1Controller) HandleAuditLogsGetAll() errchain.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 {
			page = 1
		}
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		if pageSize < 1 || pageSize > 1000 {
			pageSize = 1000
		}
		auth := services.NewContext(r.Context())
		total, err := ctrl.repo.AuditLogs.Count(r.Context(), auth.GID)
		if err != nil {
			return err
		}
		entries, err := ctrl.repo.AuditLogs.GetPage(r.Context(), auth.GID, pageSize, (page-1)*pageSize)
		if err != nil {
			return err
		}
		totalPages := (total + pageSize - 1) / pageSize
		return server.JSON(w, http.StatusOK, AuditLogPage{
			Items: entries, Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages,
		})
	}
}

func (ctrl *V1Controller) HandleAuditLogsClear() errchain.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		if ctrl.isDemo {
			return validate.NewRequestError(errors.New("clearing the activity log is not allowed in demo mode"), http.StatusForbidden)
		}
		groupID, err := uuid.Parse(chi.URLParam(r, "groupId"))
		if err != nil || groupID == uuid.Nil {
			return validate.NewRequestError(errors.New("invalid collection ID"), http.StatusBadRequest)
		}
		if _, err := ctrl.repo.Groups.GroupByID(r.Context(), groupID); err != nil {
			return err
		}

		completed, err := ctrl.repo.AuditLogs.Clear(r.Context(), groupID)
		if err != nil {
			return err
		}
		auth := services.NewContext(r.Context())
		log.Info().Str("collection_id", groupID.String()).Str("user_id", auth.UID.String()).
			Int64("deleted_entries", completed).Msg("activity log cleared")

		return server.JSON(w, http.StatusOK, struct {
			Completed int64 `json:"completed"`
		}{Completed: completed})
	}
}
