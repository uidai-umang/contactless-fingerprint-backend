package model

import "time"

// Operator represents a data collection operator
type Operator struct {
	OperatorID    string    `json:"operator_id"`
	OperatorRefID string    `json:"operator_ref_id"`
	Status        string    `json:"status"`
	IsFraud       bool      `json:"is_fraud"`
	DateCreated   time.Time `json:"date_created"`
	DateModified  time.Time `json:"date_modified"`
}

// Resident — no PII stored
type Resident struct {
	ResidentPseudonymID string `json:"resident_pseudonym_id"`
	ResidentRefID       string `json:"-"`
	ParticipantID       string `json:"-"`
	AgeGroup            string `json:"age_group"`
	Gender              string `json:"gender"`
}

// Client declares capture_mode per request; can't be inferred from finger_type
// since LEFT_THUMB/RIGHT_THUMB are valid in both SEQUENTIAL and SLAP.
const (
	CaptureModeSequential = "SEQUENTIAL"
	CaptureModeSlap       = "SLAP"
)

// Consent — no session concept, tied to resident + operator directly
type Consent struct {
	ConsentID           string    `json:"consent_id"`
	ResidentPseudonymID string    `json:"resident_pseudonym_id"`
	Consented           bool      `json:"consented"`
	LanguageShown       string    `json:"language_shown"`
	OperatorID          string    `json:"operator_id"`
	CreatedAt           time.Time `json:"created_at"`
}

// Capture — image lives in CEPH, only the key is stored here
type Capture struct {
	CaptureID           string     `json:"capture_id"`
	ResidentPseudonymID string     `json:"resident_pseudonym_id"`
	OperatorID          string     `json:"operator_id"`
	FingerType          string     `json:"finger_type"`
	Hand                string     `json:"hand"`
	CaptureMode         string     `json:"capture_mode"`
	Nfiq2Score          float64    `json:"nfiq2_score"`
	BlurScore           float64    `json:"blur_score"`
	BrightnessScore     float64    `json:"brightness_score"`
	GlareScore          float64    `json:"glare_score"`
	AttemptCount        int        `json:"attempt_count"`
	DegradedFlag        bool       `json:"degraded_flag"`
	CephObjectKey       string     `json:"ceph_object_key"`
	ImageChecksum       string     `json:"image_checksum"`
	WrappedDekRef       string     `json:"wrapped_dek_ref"`
	CameraModel         string     `json:"camera_model"`
	CameraResolution    string     `json:"camera_resolution"`
	DeviceModel         string     `json:"device_model"`
	UploadStatus        string     `json:"upload_status"`
	UploadAttempts      int        `json:"upload_attempts"`
	CreatedAt           time.Time  `json:"created_at"`
	UploadedAt          *time.Time `json:"uploaded_at"`
}

type AuditLog struct {
	LogID       string    `json:"log_id"`
	EventType   string    `json:"event_type"`
	OperatorID  string    `json:"operator_id"`
	DeviceID    string    `json:"device_id"`
	PayloadHash string    `json:"payload_hash"`
	IPAddress   string    `json:"ip_address"`
	CreatedAt   time.Time `json:"created_at"`
}

// ── Request / Response structs ──────────────────────────────────

type ResidentLookupRequest struct {
	ResidentRefID string `json:"resident_ref_id" binding:"required"`
	DateOfBirth   string `json:"date_of_birth" binding:"required"`
	Gender        string `json:"gender" binding:"required"`
}

type ResidentLookupResponse struct {
	ResidentPseudonymID string   `json:"resident_pseudonym_id"`
	Gender              string   `json:"gender"`
	AgeGroup            string   `json:"age_group"`
	CaptureMode         string   `json:"capture_mode"`
	CapturedFingers     []string `json:"captured_fingers"`
	PendingUploads      []string `json:"pending_uploads"`
	TotalCaptured       int      `json:"total_captured"`
	IsComplete          bool     `json:"is_complete"`
	IsConsented         bool     `json:"is_consented"`
}

// ConsentRequest is what the app sends after the resident answers the consent screen.
// Consented is a pointer so that an explicit false is accepted but a missing field is rejected.
type ConsentRequest struct {
	ResidentPseudonymID string `json:"resident_pseudonym_id" binding:"required"`
	Consented           *bool  `json:"consented" binding:"required"`
	LanguageShown       string `json:"language_shown"`
}

type ConsentResponse struct {
	ResidentPseudonymID string `json:"resident_pseudonym_id"`
	IsConsented         bool   `json:"is_consented"`
}

type CaptureRequest struct {
	ResidentPseudonymID string  `json:"resident_pseudonym_id" binding:"required"`
	ParticipantID       string  `json:"participant_id"`
	OperatorID          string  `json:"operator_id" binding:"required"`
	CaptureMode         string  `json:"capture_mode" binding:"required"` // SEQUENTIAL | SLAP
	FingerType          string  `json:"finger_type" binding:"required"`
	Hand                string  `json:"hand" binding:"required"`
	Nfiq2Score          float64 `json:"nfiq2_score"`
	BlurScore           float64 `json:"blur_score"`
	BrightnessScore     float64 `json:"brightness_score"`
	GlareScore          float64 `json:"glare_score"`
	AttemptCount        int     `json:"attempt_count"`
	DegradedFlag        bool    `json:"degraded_flag"`
	ImageChecksum       string  `json:"image_checksum"`
	CameraModel         string  `json:"camera_model"`
	CameraResolution    string  `json:"camera_resolution"`
	DeviceModel         string  `json:"device_model"`
	EncryptedSessionKey string  `json:"encrypted_session_key" binding:"required"`
	IV                  string  `json:"iv" binding:"required"`
	Hmac                string  `json:"hmac" binding:"required"`
	Thumbprint          string  `json:"thumbprint" binding:"required"`
}

type BatchCaptureRequest struct {
	Captures []CaptureRequest `json:"captures" binding:"required"`
}

type CaptureResponse struct {
	CaptureID     string `json:"capture_id"`
	FingerType    string `json:"finger_type"`
	UploadStatus  string `json:"upload_status"`
	TotalCaptured int    `json:"total_captured"`
	IsComplete    bool   `json:"is_complete"`
}

// DevResetRequest wipes a resident -- dev/test only
type DevResetRequest struct {
	ResidentRefID string `json:"resident_ref_id" binding:"required"`
}

type OperatorLookupRequest struct {
	OperatorRefID string `json:"operator_ref_id" binding:"required"`
}

type OperatorLookupResponse struct {
	OperatorID    string `json:"operator_id"`
	OperatorRefID string `json:"operator_ref_id"`
	Status        string `json:"status"`
}

type RefreshToken struct {
	TokenID    string     `json:"-"`
	OperatorID string     `json:"-"`
	TokenHash  string     `json:"-"`
	ExpiresAt  time.Time  `json:"-"`
	RevokedAt  *time.Time `json:"-"`
	CreatedAt  time.Time  `json:"-"`
}

type AuthTokenRequest struct {
	OperatorRefID string `json:"operator_ref_id" binding:"required"`
}

type AuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"` // seconds until access_token expires
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// AllowedOperatorRequest adds an operator_ref_id to the allowed list.
type AllowedOperatorRequest struct {
	OperatorRefID string `json:"operator_ref_id" binding:"required"`
}

// OperatorFraudRequest marks (true) or clears (false) the fraud flag.
// IsFraud is a pointer so an explicit false is accepted.
type OperatorFraudRequest struct {
	OperatorRefID string `json:"operator_ref_id" binding:"required"`
	IsFraud       *bool  `json:"is_fraud" binding:"required"`
}
