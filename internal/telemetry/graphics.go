// SPDX-License-Identifier: GPL-3.0-only

package telemetry

type GraphicsAdapter struct {
	ID           string `json:"id"`
	Manufacturer string `json:"manufacturer,omitempty"`
	Model        string `json:"model,omitempty"`
	DeviceID     string `json:"device_id,omitempty"`
}
