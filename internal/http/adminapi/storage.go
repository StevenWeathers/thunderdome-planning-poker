package adminapi

import (
	"net/http"
	"slices"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// storageMaxPageSize keeps a page of the report from being the whole instance
const storageMaxPageSize = 100

func storagePage(r *http.Request) (limit int, offset int) {
	limit, offset = web.LimitOffset(r)

	return min(limit, storageMaxPageSize), offset
}

func (s *Service) storageFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	ctx := r.Context()
	sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
	s.Logger.Ctx(ctx).Error(action+" error", zap.Error(err), zap.String("session_user_id", sessionUserID))
	web.Failure(w, http.StatusInternalServerError, err)
}

// handleGetStorageTotals gets how much each kind of file takes up
//
//	@Summary		Get Storage Totals
//	@Description	get the bytes each kind of file takes up across the instance, from the recorded sizes
//	@Tags			admin
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=thunderdome.StorageTotals}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/storage [get]
func (s *Service) handleGetStorageTotals() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		totals, err := s.AdminDataSvc.StorageTotals(r.Context())
		if err != nil {
			s.storageFailure(w, r, "handleGetStorageTotals", err)
			return
		}

		web.Success(w, http.StatusOK, totals, nil)
	}
}

// handleGetStorageOwners gets the organizations, teams or users that keep files
//
//	@Summary		Get Storage Owners
//	@Description	get what organizations (with their departments, teams and projects), teams outside of any
//	@Description	organization or users keep, broken down by kind of file. No file names or contents are returned.
//	@Tags			admin
//	@Produce		json
//	@Param			type	query	string	false	"Who to list"			Enums(organization, team, user)	default(organization)
//	@Param			sort	query	string	false	"total, name or a kind"	default(total)
//	@Param			order	query	string	false	"Sort order"			Enums(asc, desc)	default(desc)
//	@Param			limit	query	int		false	"Max number of results to return, at most 100"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.StorageOwner}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/storage/owners [get]
func (s *Service) handleGetStorageOwners() http.HandlerFunc {
	ownerTypes := []string{
		thunderdome.StorageOwnerOrganization, thunderdome.StorageOwnerTeam, thunderdome.StorageOwnerUser,
	}
	sorts := append([]string{thunderdome.StorageSortTotal, thunderdome.StorageSortName}, thunderdome.StorageKinds...)

	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		ownerType, sort, order := query.Get("type"), query.Get("sort"), query.Get("order")
		if ownerType == "" {
			ownerType = thunderdome.StorageOwnerOrganization
		}
		if sort == "" {
			sort = thunderdome.StorageSortTotal
		}
		if order == "" {
			order = "desc"
		}
		if !slices.Contains(ownerTypes, ownerType) || !slices.Contains(sorts, sort) ||
			(order != "asc" && order != "desc") {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_STORAGE_QUERY"))
			return
		}
		limit, offset := storagePage(r)

		owners, count, err := s.AdminDataSvc.StorageOwners(r.Context(), ownerType, sort, order == "desc", limit, offset)
		if err != nil {
			s.storageFailure(w, r, "handleGetStorageOwners", err)
			return
		}

		web.Success(w, http.StatusOK, owners, &web.Pagination{Count: count, Limit: limit, Offset: offset})
	}
}

// storageLimitMeta is the page of limit use, with how many are near a limit
type storageLimitMeta struct {
	web.Pagination
	// NearLimitCount is how many projects and wiki owners are at 80% or more of a limit, over every page
	NearLimitCount int `json:"nearLimitCount"`
} //	@name	StorageLimitMeta

// handleGetStorageLimits gets how much of their limits projects and wiki owners have used
//
//	@Summary		Get Storage Limit Use
//	@Description	get how much of the image and attachment limits the instance enforces each project and wiki owner has
//	@Description	used, the fullest first. Those at 80% and above are flagged.
//	@Tags			admin
//	@Produce		json
//	@Param			limit	query	int	false	"Max number of results to return, at most 100"
//	@Param			offset	query	int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.StorageLimitUse,meta=StorageLimitMeta}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/storage/limits [get]
func (s *Service) handleGetStorageLimits() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset := storagePage(r)

		use, count, near, err := s.AdminDataSvc.StorageLimitUse(r.Context(), thunderdome.StorageLimits{
			SubscriptionsEnabled: s.Config.SubscriptionsEnabled,
			ImagesBytes:          thunderdome.ProjectImagesMaxTotalBytes,
			ImagesFreeBytes:      thunderdome.ProjectImagesMaxFreeBytes,
			AttachmentsBytes:     s.Config.ProjectAttachmentsMaxBytes,
		}, limit, offset)
		if err != nil {
			s.storageFailure(w, r, "handleGetStorageLimits", err)
			return
		}

		web.Success(w, http.StatusOK, use, &storageLimitMeta{
			Pagination: web.Pagination{Count: count, Limit: limit, Offset: offset}, NearLimitCount: near,
		})
	}
}
