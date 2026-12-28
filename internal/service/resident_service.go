package service

import (
	"time"

	"contactless-fingerprint-backend/internal/model"
	"contactless-fingerprint-backend/internal/repository"
)

type ResidentService struct {
	residentRepo *repository.ResidentRepository
	captureRepo  *repository.CaptureRepository
	consentRepo  *repository.ConsentRepository
}

func NewResidentService(residentRepo *repository.ResidentRepository, captureRepo *repository.CaptureRepository, consentRepo *repository.ConsentRepository) *ResidentService {
	return &ResidentService{
		residentRepo: residentRepo,
		captureRepo:  captureRepo,
		consentRepo:  consentRepo,
	}
}

// FindOrCreateResident finds or creates a resident by Mitra ref id, then
// fetches their capture progress and returns a summary including which
// fingers are done and whether the resident is complete.
func (s *ResidentService) FindOrCreateResident(refID string, dob time.Time, gender, ageGroup string) (*model.ResidentLookupResponse, error) {
	resident, err := s.residentRepo.FindOrCreateByRefID(refID, dob, gender, ageGroup)
	if err != nil {
		return nil, err
	}

	return s.residentSummary(resident)
}

// AttachParticipant stores participantID on the resident with this ref id.
func (s *ResidentService) AttachParticipant(participantID, refID string) error {
	return s.residentRepo.AttachParticipant(refID, participantID)
}

// GetByParticipantID returns the resident behind a participant ID with their
// capture progress, or repository.ErrNotFound.
func (s *ResidentService) GetByParticipantID(participantID string) (*model.ParticipantResponse, error) {
	resident, err := s.residentRepo.FindByParticipantID(participantID)
	if err != nil {
		return nil, err
	}

	summary, err := s.residentSummary(resident)
	if err != nil {
		return nil, err
	}

	return &model.ParticipantResponse{
		ParticipantID:          resident.ParticipantID,
		ResidentLookupResponse: *summary,
	}, nil
}

// residentSummary builds the response shared by /residents/lookup and
// GET /participants/{participant_id}: ids, gender, age group, capture progress
// and consent.
func (s *ResidentService) residentSummary(resident *model.Resident) (*model.ResidentLookupResponse, error) {
	// Fetch capture progress for the resident
	captures, err := s.captureRepo.GetByResidentID(resident.ResidentPseudonymID)
	if err != nil {
		return nil, err
	}

	// Build list of captured fingers and pending uploads
	capturedFingers := []string{}
	pendingUploads := []string{}

	for _, c := range captures {
		if c.UploadStatus == "UPLOADED" {
			capturedFingers = append(capturedFingers, c.FingerType)
		}

		if c.UploadStatus == "PENDING" {
			pendingUploads = append(pendingUploads, c.FingerType)
		}
	}

	// A resident's capture mode is whatever mode their captures were made in.
	// Empty when there are no captures yet.
	captureMode := ""
	if len(captures) > 0 {
		captureMode = captures[0].CaptureMode
	}

	// Required count depends on the resident's capture mode. Unset defaults to
	// the SEQUENTIAL count -- harmless, since len(capturedFingers) is 0 then.
	requiredCount := 10
	if captureMode == model.CaptureModeSlap {
		requiredCount = 4
	}
	isComplete := len(capturedFingers) >= requiredCount

	isConsented, err := s.consentRepo.IsConsented(resident.ResidentPseudonymID)

	if err != nil {
		return nil, err
	}

	return &model.ResidentLookupResponse{
		ResidentPseudonymID: resident.ResidentPseudonymID,
		Gender:              resident.Gender,
		AgeGroup:            resident.AgeGroup,
		CaptureMode:         captureMode,
		CapturedFingers:     capturedFingers,
		PendingUploads:      pendingUploads,
		TotalCaptured:       len(capturedFingers),
		IsComplete:          isComplete,
		IsConsented:         isConsented,
	}, nil
}

// Reset wipes a resident for testing purposes -- dev only
func (s *ResidentService) Reset(refID string) error {
	return s.residentRepo.DeleteByRefID(refID)
}
