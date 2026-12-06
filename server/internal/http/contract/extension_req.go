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
