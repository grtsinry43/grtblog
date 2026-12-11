package contract

type CreateExtensionSourceReq struct {
	Name      string `json:"name"`
	GitURL    string `json:"gitUrl"`
	Ref       string `json:"ref"`
	AuthToken string `json:"authToken"`
}

type UpdateExtensionSourceReq struct {
	Name           *string `json:"name"`
	GitURL         *string `json:"gitUrl"`
	Ref            *string `json:"ref"`
	AuthToken      *string `json:"authToken"`
	ClearAuthToken bool    `json:"clearAuthToken"`
}

type InstallExtensionReq struct {
	SourceID  int64  `json:"sourceId"`
	Name      string `json:"name"`
	CommitSHA string `json:"commitSha"`
}

type UpgradeExtensionReq struct {
	CommitSHA string `json:"commitSha"`
}

type ToggleExtensionEnabledReq struct {
	Enabled bool `json:"enabled"`
}

type UpdateExtensionModeReq struct {
	Mode             string `json:"mode"`
	AcceptDisclaimer bool   `json:"acceptDisclaimer"`
}

type SiteEffectScheduleReq struct {
	Type  string `json:"type"`
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"`
}

type SiteEffectRuleReq struct {
	Use      string                 `json:"use"`
	Enabled  bool                   `json:"enabled"`
	Params   map[string]string      `json:"params,omitempty"`
	Schedule *SiteEffectScheduleReq `json:"schedule,omitempty"`
	Routes   []string               `json:"routes,omitempty"`
}

type UpdateSiteEffectsReq struct {
	Enabled bool                `json:"enabled"`
	Rules   []SiteEffectRuleReq `json:"rules"`
}
