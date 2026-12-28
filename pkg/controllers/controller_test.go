package controllers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/rancher/scc-operator/internal/initializer"
	v1 "github.com/rancher/scc-operator/pkg/apis/scc.cattle.io/v1"
)

func registrationWithVersion(mode v1.RegistrationMode, activated bool, productVersion *string) *v1.Registration {
	return &v1.Registration{
		Spec: v1.RegistrationSpec{Mode: mode},
		Status: v1.RegistrationStatus{
			ActivationStatus: v1.SystemActivationState{
				Activated:      activated,
				ProductVersion: productVersion,
			},
		},
	}
}

func withLastValidated(registration *v1.Registration, lastValidated time.Time) *v1.Registration {
	registration.Status.ActivationStatus.LastValidatedTS = &metav1.Time{Time: lastValidated}
	return registration
}

func TestNeedsProductVersionBackfill(t *testing.T) {
	// minBackfillRetryInterval reads DevMode, which blocks until initialized.
	// The test offsets below hold for both dev and prod retry intervals.
	initializer.DevMode.Set(true)

	version := "2.15.1"

	tests := []struct {
		name         string
		registration *v1.Registration
		expected     bool
	}{
		{
			name:         "activated online registration without product version needs backfill",
			registration: registrationWithVersion(v1.RegistrationModeOnline, true, nil),
			expected:     true,
		},
		{
			name:         "activated online registration with product version does not need backfill",
			registration: registrationWithVersion(v1.RegistrationModeOnline, true, &version),
			expected:     false,
		},
		{
			name:         "non-activated registration does not need backfill",
			registration: registrationWithVersion(v1.RegistrationModeOnline, false, nil),
			expected:     false,
		},
		{
			name:         "offline registration does not need backfill",
			registration: registrationWithVersion(v1.RegistrationModeOffline, true, nil),
			expected:     false,
		},
		{
			name: "recently validated registration without product version does not bypass throttle",
			registration: withLastValidated(
				registrationWithVersion(v1.RegistrationModeOnline, true, nil),
				time.Now().Add(-1*time.Minute),
			),
			expected: false,
		},
		{
			name: "registration without product version validated before retry interval needs backfill",
			registration: withLastValidated(
				registrationWithVersion(v1.RegistrationModeOnline, true, nil),
				time.Now().Add(-prodBackfillRetry-time.Minute),
			),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, needsProductVersionBackfill(tt.registration))
		})
	}
}

func TestRegistrationNeedsVersionSync(t *testing.T) {
	oldVersion := "2.15.1"
	currentVersion := "2.15.3"

	tests := []struct {
		name         string
		registration *v1.Registration
		expected     bool
	}{
		{
			name:         "missing product version triggers sync",
			registration: registrationWithVersion(v1.RegistrationModeOnline, true, nil),
			expected:     true,
		},
		{
			name:         "different product version triggers sync",
			registration: registrationWithVersion(v1.RegistrationModeOnline, true, &oldVersion),
			expected:     true,
		},
		{
			name:         "matching product version does not trigger sync",
			registration: registrationWithVersion(v1.RegistrationModeOnline, true, &currentVersion),
			expected:     false,
		},
		{
			name:         "non-activated registration does not trigger sync",
			registration: registrationWithVersion(v1.RegistrationModeOnline, false, nil),
			expected:     false,
		},
		{
			name:         "offline registration does not trigger sync",
			registration: registrationWithVersion(v1.RegistrationModeOffline, true, &oldVersion),
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, registrationNeedsVersionSync(tt.registration, currentVersion))
		})
	}
}
