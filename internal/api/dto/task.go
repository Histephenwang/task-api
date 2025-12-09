package dto

type CreateTaskReq struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	CronExpr   string `json:"CronExpr"`
	DelaySec   int64  `json:"DelaySec"`   // 单位是秒
	Target     string `json:"Target"`     // 执行目标
	MaxRetry   int    `json:"MaxRetry"`   // 最大重试次数
	TimeoutSec int    `json:"TimeoutSec"` // 超时时间
}

type CreateTaskResp struct {
	ID string `json:"id"`
}
