package auth

import (
	"time"

	"github.com/gunk2/go-base/internal/domain/shared"
)

// VerificationID value object
type VerificationID struct {
	value int64
}

func NewVerificationID(value int64) VerificationID {
	return VerificationID{value: value}
}

func (id VerificationID) Value() int64  { return id.value }
func (id VerificationID) IsEmpty() bool { return id.value == 0 }

// Verification aggregate for OTP verification flow
type Verification struct {
	shared.AggregateRoot

	id         VerificationID
	key        VerificationKey
	otp        OTP
	purpose    VerificationPurpose
	isVerified bool
	isDeleted  bool
	createdAt  time.Time
	verifiedAt time.Time
}

// NewVerification creates a new verification request.
// ID is initially empty and set after persistence via SetID.
func NewVerification(
	key VerificationKey,
	purpose VerificationPurpose,
	otpTTLMinutes int,
) *Verification {
	return &Verification{
		key:        key,
		purpose:    purpose,
		otp:        NewOTP(otpTTLMinutes),
		isVerified: false,
		isDeleted:  false,
		createdAt:  time.Now().UTC(),
	}
}

// SetID assigns the DB-generated ID after persistence and emits the creation event
func (v *Verification) SetID(id VerificationID) {
	v.id = id
	v.AddEvent(NewOTPGeneratedEvent(v))
}

// Reconstitute recreates verification from storage
func ReconstituteVerification(
	id VerificationID,
	key VerificationKey,
	otp OTP,
	purpose VerificationPurpose,
	isVerified bool,
	isDeleted bool,
	createdAt time.Time,
	verifiedAt time.Time,
) *Verification {
	return &Verification{
		id:         id,
		key:        key,
		otp:        otp,
		purpose:    purpose,
		isVerified: isVerified,
		isDeleted:  isDeleted,
		createdAt:  createdAt,
		verifiedAt: verifiedAt,
	}
}

// Getters
func (v *Verification) ID() VerificationID           { return v.id }
func (v *Verification) Key() VerificationKey         { return v.key }
func (v *Verification) OTP() OTP                     { return v.otp }
func (v *Verification) Purpose() VerificationPurpose { return v.purpose }
func (v *Verification) IsVerified() bool             { return v.isVerified }
func (v *Verification) IsDeleted() bool              { return v.isDeleted }
func (v *Verification) CreatedAt() time.Time         { return v.createdAt }
func (v *Verification) VerifiedAt() time.Time        { return v.verifiedAt }

// Verify verifies the OTP code
func (v *Verification) Verify(code string) error {
	if v.isDeleted {
		return ErrOTPNotFound
	}

	if v.isVerified {
		return ErrVerificationFailed
	}

	if err := v.otp.Verify(code); err != nil {
		return err
	}

	v.isVerified = true
	v.verifiedAt = time.Now().UTC()
	v.AddEvent(NewOTPVerifiedEvent(v))

	return nil
}

// MarkAsUsed marks the verification as used/deleted
func (v *Verification) MarkAsUsed() {
	v.isDeleted = true
}

// CanCreateUser checks if this verification allows user creation
func (v *Verification) CanCreateUser() bool {
	return v.isVerified && !v.isDeleted && v.purpose == PurposeRegistration
}

// Session represents a user session with tokens
type Session struct {
	shared.AggregateRoot

	userID    int64
	tokenPair TokenPair
	isActive  bool
	createdAt time.Time
	expiresAt time.Time
}

// NewSession creates a new session
func NewSession(userID int64, tokenPair TokenPair) *Session {
	return &Session{
		userID:    userID,
		tokenPair: tokenPair,
		isActive:  true,
		createdAt: time.Now().UTC(),
		expiresAt: tokenPair.RefreshTokenExpiresAt,
	}
}

func (s *Session) UserID() int64        { return s.userID }
func (s *Session) TokenPair() TokenPair { return s.tokenPair }
func (s *Session) IsActive() bool       { return s.isActive }
func (s *Session) CreatedAt() time.Time { return s.createdAt }
func (s *Session) ExpiresAt() time.Time { return s.expiresAt }

// Invalidate marks the session as inactive
func (s *Session) Invalidate() {
	s.isActive = false
}

// IsExpired checks if session has expired
func (s *Session) IsExpired() bool {
	return time.Now().UTC().After(s.expiresAt)
}
