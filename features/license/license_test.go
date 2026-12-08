package license

import (
	"context"
	"testing"
)

// TestStubStore verifies the behaviour of the StubStore implementation.
// It checks that:
//  1. A key that has not been created is reported as invalid and
//     returns an error.
//  2. Creating a license key succeeds.
//  3. After creation, the key is reported as valid and no error
//     is returned.
func TestStubStore(t *testing.T) {
	store := NewStubStore()
	ctx := context.Background()
	key := "test-key"

	// 1. Validate a key that does not exist yet.
	ok, err := store.ValidateKey(ctx, key)
	if err == nil || ok {
		t.Fatalf("expected error and false for missing key, got ok=%v err=%v", ok, err)
	}

	// 2. Create a new license key.
	if err := store.CreateLicense(ctx, key, 0); err != nil {
		t.Fatalf("CreateLicense returned error: %v", err)
	}

	// 3. Validate the newly created key.
	ok, err = store.ValidateKey(ctx, key)
	if err != nil || !ok {
		t.Fatalf("ValidateKey failed after creation: ok=%v err=%v", ok, err)
	}
}
