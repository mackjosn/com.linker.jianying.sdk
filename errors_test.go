package jianying

import (
	"errors"
	"testing"
)

// =============================================================================
// Error Definition Tests
// =============================================================================

func TestErrorVariablesExist(t *testing.T) {
	// Draft folder errors
	testError(t, ErrFolderNotFound, "draft folder not found")
	testError(t, ErrFolderNotWritable, "draft folder is not writable")

	// Draft errors
	testError(t, ErrDraftExists, "draft with this name already exists")
	testError(t, ErrDraftNotFound, "draft not found")
	testError(t, ErrDraftInvalid, "invalid draft data")

	// Track errors
	testError(t, ErrTrackNotFound, "track not found")
	testError(t, ErrTrackExists, "track already exists")
	testError(t, ErrInvalidTrackType, "invalid track type")

	// Segment errors
	testError(t, ErrSegmentExists, "segment already exists at this time range")
	testError(t, ErrSegmentNotFound, "segment not found")
	testError(t, ErrSegmentOverlap, "segment overlaps with existing segment")
	testError(t, ErrInvalidTimerange, "invalid timerange: start time is negative or duration is zero")
	testError(t, ErrTimerangeOverflow, "timerange exceeds maximum bounds")

	// Material errors
	testError(t, ErrMaterialNotFound, "material file not found")
	testError(t, ErrMaterialReadFailed, "failed to read material file")
	testError(t, ErrMaterialTypeInvalid, "invalid material type")
	testError(t, ErrMaterialDurationInvalid, "material has invalid duration")
	testError(t, ErrFFprobeNotFound, "ffprobe executable not found")
	testError(t, ErrFFprobeFailed, "ffprobe command execution failed")

	// Effect errors
	testError(t, ErrEffectNotFound, "effect type not found")
	testError(t, ErrFilterNotFound, "filter type not found")
	testError(t, ErrTransitionNotFound, "transition type not found")
	testError(t, ErrDuplicateFade, "fade already set for this segment")
	testError(t, ErrDuplicateMask, "mask already set for this segment")
	testError(t, ErrDuplicateFilter, "filter already set for this segment")
	testError(t, ErrDuplicateTransition, "transition already set")

	// Audio errors
	testError(t, ErrAudioFadeInvalid, "invalid audio fade parameters")

	// Text errors
	testError(t, ErrTextEmpty, "text content cannot be empty")
	testError(t, ErrTextStyleInvalid, "invalid text style parameters")

	// SRT errors
	testError(t, ErrSRTFileNotFound, "SRT file not found")
	testError(t, ErrSRTParseFailed, "failed to parse SRT file")
	testError(t, ErrSRTFormatInvalid, "invalid SRT format")

	// Export/Save errors
	testError(t, ErrSaveFailed, "failed to save draft")
	testError(t, ErrExportFailed, "failed to export draft")
	testError(t, ErrJSONMarshalFailed, "failed to marshal data to JSON")
	testError(t, ErrJSONUnmarshalFailed, "failed to unmarshal JSON data")
}

func testError(t *testing.T, err error, expectedMsg string) {
	if err == nil {
		t.Errorf("Error %T should not be nil", err)
		return
	}
	if err.Error() != expectedMsg {
		t.Errorf("Error message = %q, expected %q", err.Error(), expectedMsg)
	}
}

// =============================================================================
// DraftError Tests
// =============================================================================

func TestNewDraftError(t *testing.T) {
	// Test with nil error
	result := NewDraftError(nil, "context")
	if result != nil {
		t.Error("NewDraftError with nil should return nil")
	}

	// Test with actual error
	baseErr := ErrMaterialNotFound
	result = NewDraftError(baseErr, "failed to load video")
	if result == nil {
		t.Fatal("NewDraftError should not return nil")
	}

	// Check error message
	expected := "failed to load video: material file not found"
	if result.Error() != expected {
		t.Errorf("Error() = %q, expected %q", result.Error(), expected)
	}
}

func TestDraftErrorUnwrap(t *testing.T) {
	baseErr := ErrMaterialNotFound
	wrappedErr := NewDraftError(baseErr, "context")

	unwrapped := errors.Unwrap(wrappedErr)
	if unwrapped != baseErr {
		t.Errorf("Unwrap() should return baseErr, got %v", unwrapped)
	}
}

func TestDraftErrorIs(t *testing.T) {
	baseErr := ErrMaterialNotFound
	wrappedErr := NewDraftError(baseErr, "context")

	// Test Is with same base error
	if !errors.Is(wrappedErr, baseErr) {
		t.Error("errors.Is(wrappedErr, baseErr) should return true")
	}

	// Test Is with different error
	if errors.Is(wrappedErr, ErrFFprobeNotFound) {
		t.Error("errors.Is(wrappedErr, ErrFFprobeNotFound) should return false")
	}
}

func TestDraftErrorEmptyContext(t *testing.T) {
	baseErr := ErrDraftNotFound
	wrappedErr := NewDraftError(baseErr, "")

	// Empty context should just return the base error message
	if wrappedErr.Error() != "draft not found" {
		t.Errorf("Error with empty context = %q, expected %q", wrappedErr.Error(), "draft not found")
	}
}

// =============================================================================
// Error Usage Examples (Documentation Tests)
// =============================================================================

func TestErrorMatching(t *testing.T) {
	// Simulate a function that returns an error
	err := ErrMaterialNotFound

	// Test direct comparison
	if err != ErrMaterialNotFound {
		t.Error("Direct error comparison failed")
	}

	// Test using errors.Is
	if !errors.Is(err, ErrMaterialNotFound) {
		t.Error("errors.Is comparison failed")
	}
}

func TestErrorWrapping(t *testing.T) {
	// Simulate wrapping an error
	wrapped := NewDraftError(ErrFFprobeFailed, "video material creation")

	// Test that errors.Is works through wrapping
	if !errors.Is(wrapped, ErrFFprobeFailed) {
		t.Error("errors.Is should work through DraftError wrapping")
	}
}
