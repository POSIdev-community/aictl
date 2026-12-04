package settings

import (
	"encoding/json"
	"fmt"

	v112 "github.com/POSIdev-community/aiproj/model/v1_12"
	v113 "github.com/POSIdev-community/aiproj/model/v1_13"
)

func (s *ScanSettings) UpdateFromV113(p *v113.AIProj) error {
	if p == nil {
		return fmt.Errorf("aiproj 1.13 payload is nil")
	}

	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal aiproj 1.13: %w", err)
	}

	var converted v112.AIProj
	if err := json.Unmarshal(data, &converted); err != nil {
		return fmt.Errorf("convert aiproj 1.13 to 1.12 model: %w", err)
	}

	if err := s.UpdateFromV112(&converted); err != nil {
		return err
	}

	if p.UseWeaknessDetection != nil {
		s.WhiteBoxSettings.UseWeaknessDetection = *p.UseWeaknessDetection
	}

	return nil
}
