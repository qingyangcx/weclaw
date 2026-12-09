package agent

import "testing"

func TestPickAllowOption(t *testing.T) {
	tests := []struct {
		name    string
		options []permissionOption
		want    string
	}{
		{
			name: "prefers allow_once over allow_always",
			options: []permissionOption{
				{OptionID: "always", Kind: "allow_always"},
				{OptionID: "once", Kind: "allow_once"},
				{OptionID: "no", Kind: "reject_once"},
			},
			want: "once",
		},
		{
			name: "falls back to allow_always",
			options: []permissionOption{
				{OptionID: "no", Kind: "reject_once"},
				{OptionID: "always", Kind: "allow_always"},
			},
			want: "always",
		},
		{
			name:    "accepts the bare allow kind",
			options: []permissionOption{{OptionID: "yes", Kind: "allow"}},
			want:    "yes",
		},
		{
			name: "accepts other allow-prefixed kinds",
			options: []permissionOption{
				{OptionID: "no", Kind: "reject_always"},
				{OptionID: "session", Kind: "allow_session"},
			},
			want: "session",
		},
		{
			name:    "never picks a reject option",
			options: []permissionOption{{OptionID: "no", Kind: "reject_once"}},
			want:    "allow",
		},
		{
			name: "defaults when no options are offered",
			want: "allow",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pickAllowOption(tt.options); got != tt.want {
				t.Fatalf("pickAllowOption() = %q, want %q", got, tt.want)
			}
		})
	}
}
