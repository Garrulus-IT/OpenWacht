// SPDX-License-Identifier: AGPL-3.0-only

package msiid

import "testing"

// TestFesteWerte: Die UpgradeCodes stehen in jeder Installation; ändern sie
// sich, findet weder ein neues MSI noch das Setup den installierten Agent.
func TestFesteWerte(t *testing.T) {
	for arch, want := range map[string]string{
		"amd64": "{F63C3028-BE6B-54E6-9D12-2B296304524F}",
		"arm64": "{118E370F-8A4C-5B8D-80F6-96A5D968D40F}",
	} {
		if got := UpgradeCode(arch); got != want {
			t.Errorf("UpgradeCode(%s) = %s, erwartet %s", arch, got, want)
		}
	}
	if got := ProductCode("amd64", "1.0.15"); got != "{D51D3693-8227-50DA-BEAB-A6CC203FA84D}" {
		t.Errorf("ProductCode = %s", got)
	}
}
