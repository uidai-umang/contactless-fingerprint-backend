package model

type ParticipantRequest struct {
	ParticipantID string `json:"participant_id" binding:"required"`
	ReferenceID   string `json:"reference_id" binding:"required"`
}

type ParticipantCreatedResponse struct {
	ParticipantID string `json:"participant_id"`
}

// ParticipantResponse is what a returning participant gets: the same resident
// details and capture progress as /residents/lookup, plus the participant ID.
type ParticipantResponse struct {
	ParticipantID string `json:"participant_id"`
	ResidentLookupResponse
}

// ValidParticipantID reports whether id is 1-64 characters of [A-Za-z0-9_-].
// Applied when a participant ID is created; lookups do not re-check the format,
// because IDs copied from resident_ref_id may contain other characters.
func ValidParticipantID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}

	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '_', c == '-':
		default:
			return false
		}
	}
	return true
}
