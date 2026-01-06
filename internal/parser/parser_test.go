package parser

import (
	"errors"
	"reflect"
	"testing"
)

func TestParseURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    *ParsedURL
		wantErr error
	}{
		{
			name: "valid issue URL",
			url:  "https://github.com/owner/repo/issues/123",
			want: &ParsedURL{
				Type:     TypeIssue,
				Owner:    "owner",
				Repo:     "repo",
				Number:   123,
				Original: "https://github.com/owner/repo/issues/123",
			},
			wantErr: nil,
		},
		{
			name: "valid pull request URL",
			url:  "https://github.com/owner/repo/pull/456",
			want: &ParsedURL{
				Type:     TypePull,
				Owner:    "owner",
				Repo:     "repo",
				Number:   456,
				Original: "https://github.com/owner/repo/pull/456",
			},
			wantErr: nil,
		},
		{
			name: "valid discussion URL",
			url:  "https://github.com/owner/repo/discussions/789",
			want: &ParsedURL{
				Type:     TypeDiscussion,
				Owner:    "owner",
				Repo:     "repo",
				Number:   789,
				Original: "https://github.com/owner/repo/discussions/789",
			},
			wantErr: nil,
		},
		{
			name:    "invalid URL format",
			url:     "not-a-url",
			want:    nil,
			wantErr: ErrInvalidURLFormat,
		},
		{
			name:    "invalid URL format - missing scheme",
			url:     "github.com/owner/repo/issues/123",
			want:    nil,
			wantErr: ErrInvalidURLFormat,
		},
		{
			name:    "unsupported URL type - repository home",
			url:     "https://github.com/owner/repo",
			want:    nil,
			wantErr: ErrUnsupportedURLType,
		},
		{
			name:    "unsupported URL type - commit",
			url:     "https://github.com/owner/repo/commit/abc123",
			want:    nil,
			wantErr: ErrUnsupportedURLType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseURL(tt.url)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("ParseURL() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Errorf("ParseURL() unexpected error = %v", err)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseURL() = %v, want %v", got, tt.want)
			}
		})
	}
}
