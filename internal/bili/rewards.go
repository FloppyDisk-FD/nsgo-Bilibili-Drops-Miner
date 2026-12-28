package bili

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	missionRetryDelays  = []time.Duration{0, 1500 * time.Millisecond, 3000 * time.Millisecond}
	rewardClaimInterval = 1200 * time.Millisecond
)

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// ParseMissionRewardInfo extracts MissionRewardInfo from /x/activity_components/mission/info.
// Missing or unparseable status defaults to -1 (never 0/claimable).
func ParseMissionRewardInfo(payload map[string]any, normalizedID string) (MissionRewardInfo, error) {
	if toInt64(payload["code"]) != 0 {
		return MissionRewardInfo{}, fmt.Errorf("查询领奖信息失败: %v", payload["message"])
	}
	data, _ := payload["data"].(map[string]any)
	rewardInfo, _ := data["reward_info"].(map[string]any)
	status := -1
	if rawStatus, exists := data["status"]; exists && rawStatus != nil {
		switch v := rawStatus.(type) {
		case float64:
			status = int(v)
		case int:
			status = v
		case int64:
			status = int(v)
		case string:
			var n int
			if _, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &n); err == nil {
				status = n
			}
		}
	}
	strOr := func(m map[string]any, key, fallback string) string {
		if s, ok := m[key].(string); ok && s != "" {
			return s
		}
		if v, ok := m[key]; ok && v != nil {
			if s := fmt.Sprint(v); s != "" {
				return s
			}
		}
		return fallback
	}
	return MissionRewardInfo{
		TaskID:     strOr(data, "task_id", normalizedID),
		TaskName:   strOr(data, "task_name", normalizedID),
		Status:     status,
		Message:    strOr(data, "message", ""),
		ActID:      strOr(data, "act_id", ""),
		ActName:    strOr(data, "act_name", ""),
		RewardName: strOr(rewardInfo, "award_name", ""),
	}, nil
}

// GetMissionRewardInfo fetches reward status for taskID with rate-limit retries.
func (c *Client) GetMissionRewardInfo(ctx context.Context, taskID string) (MissionRewardInfo, error) {
	normalized := strings.TrimSpace(taskID)
	if normalized == "" {
		return MissionRewardInfo{}, errors.New("task_id 不能为空")
	}
	var payload map[string]any
	for i, delay := range missionRetryDelays {
		if err := sleepCtx(ctx, delay); err != nil {
			return MissionRewardInfo{}, err
		}
		var err error
		payload, err = c.SignedJSON(
			ctx,
			http.MethodGet,
			"https://api.bilibili.com/x/activity_components/mission/info",
			map[string]string{"task_id": normalized},
			c.missionHeaders(normalized),
			"",
			nil,
		)
		if err != nil {
			return MissionRewardInfo{}, err
		}
		if toInt64(payload["code"]) == 0 || !IsRateLimitedPayload(payload) {
			break
		}
		if i < len(missionRetryDelays)-1 {
			c.infof("查询领奖信息触发限频 task_id=%s attempt=%d/%d，稍后重试", normalized, i+1, len(missionRetryDelays))
		} else {
			c.warnf("查询领奖信息持续限频 task_id=%s attempt=%d/%d，停止重试", normalized, i+1, len(missionRetryDelays))
		}
	}
	return ParseMissionRewardInfo(payload, normalized)
}

func skippedRewardResult(info MissionRewardInfo) (MissionRewardClaimResult, bool) {
	if info.IsClaimed() {
		msg := info.Message
		if msg == "" {
			msg = "已领取"
		}
		return MissionRewardClaimResult{
			TaskID:     info.TaskID,
			TaskName:   info.TaskName,
			RewardName: info.RewardName,
			Status:     info.Status,
			Message:    msg,
			Success:    true,
			Skipped:    true,
		}, true
	}
	if !info.IsClaimable() {
		msg := info.Message
		if msg == "" {
			msg = "当前状态不可领取"
		}
		return MissionRewardClaimResult{
			TaskID:     info.TaskID,
			TaskName:   info.TaskName,
			RewardName: info.RewardName,
			Status:     info.Status,
			Message:    msg,
			Success:    false,
			Skipped:    true,
		}, true
	}
	return MissionRewardClaimResult{}, false
}

// ReceiveMissionReward claims one mission reward if claimable.
func (c *Client) ReceiveMissionReward(ctx context.Context, info MissionRewardInfo) (MissionRewardClaimResult, error) {
	if res, skip := skippedRewardResult(info); skip {
		return res, nil
	}
	csrf := c.BiliJCT()
	if csrf == "" {
		return MissionRewardClaimResult{}, errors.New("cookie 缺少 bili_jct，无法领取奖励")
	}
	form := url.Values{}
	form.Set("task_id", info.TaskID)
	form.Set("activity_id", info.ActID)
	form.Set("activity_name", info.ActName)
	form.Set("task_name", info.TaskName)
	form.Set("reward_name", info.RewardName)
	form.Set("gaia_vtoken", "")
	form.Set("receive_from", "missionPage")
	form.Set("csrf", csrf)
	form.Set("csrf_token", csrf)
	body := []byte(form.Encode())

	var payload map[string]any
	for i, delay := range missionRetryDelays {
		if err := sleepCtx(ctx, delay); err != nil {
			return MissionRewardClaimResult{}, err
		}
		var err error
		payload, err = c.SignedJSON(
			ctx,
			http.MethodPost,
			"https://api.bilibili.com/x/activity_components/mission/receive",
			map[string]string{},
			c.missionHeaders(info.TaskID),
			"application/x-www-form-urlencoded",
			body,
		)
		if err != nil {
			return MissionRewardClaimResult{}, err
		}
		if toInt64(payload["code"]) == 0 || !IsRateLimitedPayload(payload) {
			break
		}
		if i < len(missionRetryDelays)-1 {
			c.infof("领取奖励触发限频 task_id=%s attempt=%d/%d，稍后重试", info.TaskID, i+1, len(missionRetryDelays))
		} else {
			c.warnf("领取奖励持续限频 task_id=%s attempt=%d/%d，停止重试", info.TaskID, i+1, len(missionRetryDelays))
		}
	}

	rawCode, hasCode := payload["code"]
	codeStr := ""
	if hasCode && rawCode != nil {
		codeStr = fmt.Sprint(rawCode)
	}
	msg, _ := payload["message"].(string)
	if toInt64(rawCode) == 0 && hasCode {
		if msg == "" || msg == "0" {
			msg = "领取成功"
		}
		return MissionRewardClaimResult{
			TaskID:     info.TaskID,
			TaskName:   info.TaskName,
			RewardName: info.RewardName,
			Status:     6,
			Message:    msg,
			Success:    true,
			Skipped:    false,
			Code:       codeStr,
			HasCode:    hasCode,
		}, nil
	}
	if msg == "" {
		msg = "领取失败"
	}
	return MissionRewardClaimResult{
		TaskID:     info.TaskID,
		TaskName:   info.TaskName,
		RewardName: info.RewardName,
		Status:     info.Status,
		Message:    msg,
		Success:    false,
		Skipped:    false,
		Code:       codeStr,
		HasCode:    hasCode,
	}, nil
}

// ReceiveAllMissionRewards expands aggregate task IDs to checkpoint IDs and attempts to claim each.
func (c *Client) ReceiveAllMissionRewards(ctx context.Context, taskIDs []string) []MissionRewardClaimResult {
	normalized := NormalizeTaskIDs(taskIDs)
	if len(normalized) == 0 {
		return nil
	}
	var rewardTaskIDs []string
	progresses, err := c.GetTaskProgress(ctx, normalized)
	if err != nil {
		c.warnf("领取前查询子任务失败，将使用原任务 ID: %s", SanitizeError(err))
		rewardTaskIDs = ResolveRewardTaskIDs(normalized, nil)
	} else {
		rewardTaskIDs = ResolveRewardTaskIDs(normalized, progresses)
		if len(rewardTaskIDs) != len(normalized) {
			c.infof("领奖任务已展开 parent_count=%d reward_task_count=%d", len(normalized), len(rewardTaskIDs))
		}
	}

	results := make([]MissionRewardClaimResult, 0, len(rewardTaskIDs))
	for i, id := range rewardTaskIDs {
		info, err := c.GetMissionRewardInfo(ctx, id)
		if err != nil {
			results = append(results, MissionRewardClaimResult{
				TaskID:   id,
				TaskName: id,
				Status:   -1,
				Message:  SanitizeError(err),
			})
		} else {
			res, err := c.ReceiveMissionReward(ctx, info)
			if err != nil {
				results = append(results, MissionRewardClaimResult{
					TaskID:   id,
					TaskName: id,
					Status:   -1,
					Message:  SanitizeError(err),
				})
			} else {
				results = append(results, res)
			}
		}
		if i < len(rewardTaskIDs)-1 {
			if err := sleepCtx(ctx, rewardClaimInterval); err != nil {
				break
			}
		}
	}
	return results
}
