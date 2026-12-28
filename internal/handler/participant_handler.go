package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"contactless-fingerprint-backend/internal/model"
	"contactless-fingerprint-backend/internal/repository"
	"contactless-fingerprint-backend/internal/service"
)

type ParticipantHandler struct {
	residentService *service.ResidentService
}

func NewParticipantHandler(residentService *service.ResidentService) *ParticipantHandler {
	return &ParticipantHandler{residentService: residentService}
}

// Create attaches a participant ID to the resident whose resident_ref_id is
// reference_id (the UIDAI face-auth reference). The resident must already exist,
// so call /residents/lookup first. The reference ID is never returned or logged.
//
//	201 -- participant ID attached
//	400 -- missing or invalid participant_id / reference_id
//	404 -- no resident with this reference_id
//	409 -- participant_id already in use, or the resident already has one
//	500 -- unexpected error
func (h *ParticipantHandler) Create(ctx *gin.Context) {
	var req model.ParticipantRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondError(ctx, http.StatusBadRequest, "participant_id and reference_id are required")
		return
	}

	if !model.ValidParticipantID(req.ParticipantID) {
		respondError(ctx, http.StatusBadRequest,
			"participant_id must be 1 to 64 characters: letters, digits, underscore or hyphen")
		return
	}

	referenceID := strings.TrimSpace(req.ReferenceID)
	if referenceID == "" || len(referenceID) > 64 {
		respondError(ctx, http.StatusBadRequest, "reference_id is invalid")
		return
	}

	err := h.residentService.AttachParticipant(req.ParticipantID, referenceID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			respondError(ctx, http.StatusNotFound, "No resident found for this reference ID. Call /residents/lookup first")
		case errors.Is(err, repository.ErrDuplicateParticipant):
			respondError(ctx, http.StatusConflict, "Participant ID is already in use")
		case errors.Is(err, repository.ErrResidentHasParticipant):
			respondError(ctx, http.StatusConflict, "This resident already has a participant ID")
		default:
			log.Printf("Attach participant error: %v", err)
			respondError(ctx, http.StatusInternalServerError, "An unexpected error occurred")
		}
		return
	}

	ctx.JSON(http.StatusCreated, model.ParticipantCreatedResponse{ParticipantID: req.ParticipantID})
}

// Get returns the resident behind a participant ID with their capture progress,
// so a returning resident can go straight to the finger list.
//
//	200 -- found
//	404 -- no such participant
//	500 -- unexpected error
func (h *ParticipantHandler) Get(ctx *gin.Context) {
	participantID := ctx.Param("participant_id")
	if len(participantID) > 64 {
		respondError(ctx, http.StatusNotFound, "Participant not found")
		return
	}

	response, err := h.residentService.GetByParticipantID(participantID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(ctx, http.StatusNotFound, "Participant not found")
			return
		}
		log.Printf("Get participant error: %v", err)
		respondError(ctx, http.StatusInternalServerError, "An unexpected error occurred")
		return
	}

	ctx.JSON(http.StatusOK, response)
}
