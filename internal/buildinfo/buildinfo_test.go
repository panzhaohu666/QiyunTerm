// Modified by QiyunTerm contributors, 2026.

package buildinfo

import "testing"

func TestProductNameMatchesTheBuildTag(t *testing.T) {
	want, wantBadge := "QiyunTerm", ""
	if Development {
		want, wantBadge = "QiyunTerm Dev", "DEV"
	}
	if ProductName != want || Development != developmentBuild || DockBadge != wantBadge {
		t.Fatalf("ProductName = %q, want %q; Development = %t, want %t; DockBadge = %q, want %q",
			ProductName, want, Development, developmentBuild, DockBadge, wantBadge)
	}
}
