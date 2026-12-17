package handler

import (
	"bufio"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"

	appai "github.com/grtsinry43/grtblog-v2/server/internal/app/ai"
	"github.com/grtsinry43/grtblog-v2/server/internal/app/annualreport"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/contract"
	"github.com/grtsinry43/grtblog-v2/server/internal/http/response"
)

type AnnualReportHandler struct {
	svc *annualreport.Service
}

func NewAnnualReportHandler(svc *annualreport.Service) *AnnualReportHandler {
	return &AnnualReportHandler{svc: svc}
}

type AnnualReportYearsEnvelope struct {
	Code int                            `json:"code"`
	Data contract.AnnualReportYearsResp `json:"data"`
	Msg  string                         `json:"msg"`
}

type AnnualReportEnvelope struct {
	Code int                               `json:"code"`
	Data annualreport.AnnualReportResponse `json:"data"`
	Msg  string                            `json:"msg"`
}

type AnnualReportEmptyEnvelope struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// ListYears 获取有运营数据的年份列表。
// @Summary 获取年度总结可选年份
// @Tags AnnualReport
// @Produce json
// @Security BearerAuth
// @Success 200 {object} AnnualReportYearsEnvelope
// @Router /admin/annual-report/years [get]
func (h *AnnualReportHandler) ListYears(c *fiber.Ctx) error {
	years, err := h.svc.ListAvailableYears(c.UserContext())
	if err != nil {
		return err
	}
	return response.Success(c, contract.AnnualReportYearsResp{Years: years})
}

// GetReport 获取指定年份的确定性年度运营报告与已保存的 AI 定制报告。
// @Summary 获取年度运营总结
// @Tags AnnualReport
// @Produce json
// @Security BearerAuth
// @Param year path int true "统计年份"
// @Success 200 {object} AnnualReportEnvelope
// @Router /admin/annual-report/{year} [get]
func (h *AnnualReportHandler) GetReport(c *fiber.Ctx) error {
	year, err := parseYearParam(c.Params("year"))
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, err.Error())
	}
	report, err := h.svc.GetAnnualReport(c.UserContext(), year)
	if err != nil {
		return err
	}
	return response.Success(c, report)
}

// GenerateAIReportStream 站长同意后在后台异步启动年度 AI 报告生成，SSE 仅用于推送进度（客户端断开不中断后台生成）。
// @Summary 后台生成年度 AI 定制报告并订阅进度
// @Tags AnnualReport
// @Accept json
// @Produce text/event-stream
// @Security BearerAuth
// @Param year path int true "统计年份"
// @Param body body contract.GenerateAnnualAIReportReq false "AI 定制偏好"
// @Success 200 {string} string "SSE stream"
// @Router /admin/annual-report/{year}/ai/stream [post]
func (h *AnnualReportHandler) GenerateAIReportStream(c *fiber.Ctx) error {
	year, err := parseYearParam(c.Params("year"))
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, err.Error())
	}

	var req contract.GenerateAnnualAIReportReq
	_ = c.BodyParser(&req)

	snap, events, unsub, err := h.svc.StartOrAttachAIJob(year, annualreport.AIPreferences{
		ModelRecordID: req.ModelRecordID,
		Tone:          req.Tone,
		Focuses:       req.Focuses,
		OwnerNote:     req.OwnerNote,
	})
	if err != nil {
		return response.NewBizErrorWithMsg(response.ServerError, err.Error())
	}

	return streamAnnualJobEvents(c, snap, events, unsub)
}

// AttachAIReportStream 续接指定年份正在后台运行的 AI 报告生成进度（页面刷新/重进时使用）。
// @Summary 续接后台年度 AI 报告进度
// @Tags AnnualReport
// @Produce text/event-stream
// @Security BearerAuth
// @Param year path int true "统计年份"
// @Success 200 {string} string "SSE stream"
// @Router /admin/annual-report/{year}/ai/stream [get]
func (h *AnnualReportHandler) AttachAIReportStream(c *fiber.Ctx) error {
	year, err := parseYearParam(c.Params("year"))
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, err.Error())
	}

	ok, snap, events, unsub, err := h.svc.AttachAIJob(year)
	if err != nil {
		return response.NewBizErrorWithMsg(response.ServerError, err.Error())
	}
	if !ok {
		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")
		c.Set("X-Accel-Buffering", "no")
		c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
			_, _ = fmt.Fprintf(w, "data: {\"type\":\"idle\"}\n\n")
			_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
			_ = w.Flush()
		})
		return nil
	}

	return streamAnnualJobEvents(c, snap, events, unsub)
}

func streamAnnualJobEvents(
	c *fiber.Ctx,
	snap appai.JobStatus,
	events <-chan appai.JobEvent[*annualreport.StoredAIReport],
	unsub func(),
) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		defer unsub()

		writeEvent := func(payload any) error {
			data, err := json.Marshal(payload)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
				return err
			}
			return w.Flush()
		}

		if snap.Message != "" {
			if err := writeEvent(map[string]any{
				"type":    "stage",
				"stage":   snap.Stage,
				"message": snap.Message,
			}); err != nil {
				return
			}
		}
		if snap.Partial != "" {
			if err := writeEvent(map[string]any{
				"type": "opening",
				"text": snap.Partial,
			}); err != nil {
				return
			}
		}

		for ev := range events {
			var payload any
			switch ev.Type {
			case "stage":
				payload = map[string]any{"type": "stage", "stage": ev.Stage, "message": ev.Message}
			case "partial":
				payload = map[string]any{"type": "opening", "text": ev.Text}
			case "result":
				payload = map[string]any{"type": "result", "data": ev.Data}
			case "error":
				payload = map[string]any{"type": "error", "error": ev.Error}
			default:
				continue
			}
			if err := writeEvent(payload); err != nil {
				// 客户端断开连接时仅结束 SSE 订阅，后台任务继续运行
				return
			}
		}

		_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
		_ = w.Flush()
	})

	return nil
}

// DeleteAIReport 清除指定年份已持久化的 AI 定制报告。
// @Summary 删除年度 AI 定制报告
// @Tags AnnualReport
// @Produce json
// @Security BearerAuth
// @Param year path int true "统计年份"
// @Success 200 {object} AnnualReportEmptyEnvelope
// @Router /admin/annual-report/{year}/ai [delete]
func (h *AnnualReportHandler) DeleteAIReport(c *fiber.Ctx) error {
	year, err := parseYearParam(c.Params("year"))
	if err != nil {
		return response.NewBizErrorWithMsg(response.ParamsError, err.Error())
	}
	if err := h.svc.DeleteAIReport(c.UserContext(), year); err != nil {
		return err
	}
	return response.Success[any](c, nil)
}

func parseYearParam(raw string) (int, error) {
	year, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("无效的年份参数: %s", raw)
	}
	if err := annualreport.ValidateYear(year); err != nil {
		return 0, err
	}
	return year, nil
}
