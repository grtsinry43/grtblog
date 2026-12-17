package contract

import "github.com/grtsinry43/grtblog-v2/server/internal/app/annualreport"

type AnnualReportYearsResp struct {
	Years []int `json:"years"`
}

type GenerateAnnualAIReportReq struct {
	ModelRecordID int64    `json:"modelRecordId,omitempty"`
	Tone          string   `json:"tone"`
	Focuses       []string `json:"focuses"`
	OwnerNote     string   `json:"ownerNote"`
}

type AnnualReportResp = annualreport.AnnualReportResponse
