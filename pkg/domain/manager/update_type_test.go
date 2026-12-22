package manager

import "testing"

const (
	fixtureVersion1053 = "10.5.3"
)

func TestDetermineUpdateType(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		want    UpdateType
	}{
		{
			name:    "major version change",
			current: fixtureVersion100,
			latest:  "2.0.0",
			want:    UpdateMajor,
		},
		{
			name:    "minor version change",
			current: fixtureVersion100,
			latest:  fixtureVersion110,
			want:    UpdateMinor,
		},
		{
			name:    "patch version change",
			current: fixtureVersion100,
			latest:  "1.0.1",
			want:    UpdatePatch,
		},
		{
			name:    "with v prefix",
			current: "v1.0.0",
			latest:  "v2.0.0",
			want:    UpdateMajor,
		},
		{
			name:    "mixed v prefix",
			current: "v1.0.0",
			latest:  "2.0.0",
			want:    UpdateMajor,
		},
		{
			name:    "same version",
			current: fixtureVersion100,
			latest:  fixtureVersion100,
			want:    UpdatePatch,
		},
		{
			name:    "short version format major",
			current: "1.0",
			latest:  "2.0",
			want:    UpdateMajor,
		},
		{
			name:    "short version format minor",
			current: "1.0",
			latest:  "1.1",
			want:    UpdateMinor,
		},
		{
			name:    "single digit version",
			current: "1",
			latest:  "2",
			want:    UpdateMajor,
		},
		{
			name:    "empty current",
			current: "",
			latest:  fixtureVersion100,
			want:    UpdateMajor,
		},
		{
			name:    "empty latest",
			current: fixtureVersion100,
			latest:  "",
			want:    UpdateMajor,
		},
		{
			name:    "both empty",
			current: "",
			latest:  "",
			want:    UpdatePatch,
		},
		{
			name:    "complex version major",
			current: fixtureVersion1053,
			latest:  "11.0.0",
			want:    UpdateMajor,
		},
		{
			name:    "complex version minor",
			current: fixtureVersion1053,
			latest:  "10.6.0",
			want:    UpdateMinor,
		},
		{
			name:    "complex version patch",
			current: fixtureVersion1053,
			latest:  "10.5.4",
			want:    UpdatePatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetermineUpdateType(tt.current, tt.latest)
			if got != tt.want {
				t.Errorf("DetermineUpdateType(%q, %q) = %v, want %v", tt.current, tt.latest, got, tt.want)
			}
		})
	}
}
