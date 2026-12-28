package bili

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// NormalizeTaskIDs trims and drops empty task IDs.
func NormalizeTaskIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// ResolveRewardTaskIDs expands aggregate task IDs into their concrete checkpoint SIDs for claiming.
func ResolveRewardTaskIDs(taskIDs []string, progresses []TaskProgress) []string {
	byID := make(map[string]TaskProgress, len(progresses))
	for _, p := range progresses {
		if id := strings.TrimSpace(p.TaskID); id != "" {
			byID[id] = p
		}
	}
	out := make([]string, 0, len(taskIDs))
	seen := make(map[string]struct{})
	for _, taskID := range NormalizeTaskIDs(taskIDs) {
		var candidates []string
		if p, ok := byID[taskID]; ok {
			for _, cp := range p.CheckPoints {
				if sid := strings.TrimSpace(cp.SID); sid != "" {
					candidates = append(candidates, sid)
				}
			}
		}
		if len(candidates) == 0 {
			candidates = []string{taskID}
		}
		for _, c := range candidates {
			if _, dup := seen[c]; dup {
				continue
			}
			seen[c] = struct{}{}
			out = append(out, c)
		}
	}
	return out
}

// GetTaskProgress queries /x/task/totalv2 for the given task IDs.
func (c *Client) GetTaskProgress(ctx context.Context, taskIDs []string) ([]TaskProgress, error) {
	normalized := NormalizeTaskIDs(taskIDs)
	if len(normalized) == 0 {
		return nil, nil
	}
	csrf := c.BiliJCT()
	if csrf == "" {
		return nil, errors.New("cookie 缺少 bili_jct，无法查询任务进度")
	}
	payload, err := c.SignedJSON(
		ctx,
		http.MethodGet,
		"https://api.bilibili.com/x/task/totalv2",
		map[string]string{
			"csrf":         csrf,
			"task_ids":     strings.Join(normalized, ","),
			"web_location": "0.0",
		},
		c.defaultHeaders(),
		"",
		nil,
	)
	if err != nil {
		return nil, err
	}
	return ParseTaskProgressPayload(payload)
}

func firstPresent(m map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if s, isStr := v.(string); isStr && s == "" {
				continue
			}
			return v
		}
	}
	return nil
}

func coerceFloat(v any) float64 {
	switch n := v.(type) {
	case nil:
		return 0
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case float64:
		return n
	case string:
		s := strings.TrimSpace(n)
		if s == "" {
			return 0
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0
		}
		return f
	default:
		return 0
	}
}

func normalizeMapSlice(raw any) []map[string]any {
	switch v := raw.(type) {
	case map[string]any:
		return []map[string]any{v}
	case []any:
		out := make([]map[string]any, 0, len(v))
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func normalizeCheckpointSlice(raw any) []map[string]any {
	switch v := raw.(type) {
	case []any:
		return normalizeMapSlice(v)
	case map[string]any:
		for _, k := range []string{"check_points", "checkpoints", "items", "nodes"} {
			if arr, ok := v[k].([]any); ok {
				return normalizeMapSlice(arr)
			}
		}
		return []map[string]any{v}
	default:
		return nil
	}
}

func extractIndicatorValues(raw any) (float64, float64) {
	candidates := normalizeMapSlice(raw)
	if len(candidates) == 0 {
		return 0, 0
	}
	var bestCur, bestLimit, watchCur, watchLimit float64
	for _, ind := range candidates {
		kind := strings.ToLower(fmt.Sprint(firstPresent(ind, "type", "indicator_type", "indicator_id")))
		cur := coerceFloat(firstPresent(ind, "cur_value", "cur", "current", "progress"))
		limit := coerceFloat(firstPresent(ind, "limit", "target", "total", "max", "max_value"))
		switch kind {
		case "watch_time", "watch", "live_watch", "duration", "live_time":
			if limit >= watchLimit {
				watchCur = cur
				watchLimit = limit
			}
		default:
			if limit >= bestLimit {
				bestCur = cur
				bestLimit = limit
			}
		}
	}
	if watchLimit > 0 {
		return watchCur, watchLimit
	}
	return bestCur, bestLimit
}

func extractCheckpointValues(cp map[string]any) (float64, float64) {
	for _, k := range []string{"list", "indicators", "indicator"} {
		if cur, limit := extractIndicatorValues(cp[k]); limit > 0 {
			return cur, limit
		}
	}
	cur := coerceFloat(firstPresent(cp, "cur_value", "cur", "current", "progress"))
	limit := coerceFloat(firstPresent(cp, "limit", "target", "total", "max", "max_value"))
	return cur, limit
}

func parseTaskCheckpoints(raw any) []TaskCheckpointProgress {
	items := normalizeCheckpointSlice(raw)
	if len(items) == 0 {
		return nil
	}
	out := make([]TaskCheckpointProgress, 0, len(items))
	for _, item := range items {
		sid := ""
		if v := firstPresent(item, "sid", "task_id", "id", "checkpoint_id"); v != nil {
			sid = fmt.Sprint(v)
		}
		alias := sid
		if v := firstPresent(item, "alias", "task_name", "name", "title"); v != nil {
			alias = fmt.Sprint(v)
		}
		status := int(coerceFloat(firstPresent(item, "status", "task_status")))
		cur, limit := extractCheckpointValues(item)
		awardName := ""
		if v := firstPresent(item, "award_name", "reward_name"); v != nil {
			awardName = fmt.Sprint(v)
		}
		awardCount := coerceFloat(firstPresent(item, "count", "award_count", "num"))
		out = append(out, TaskCheckpointProgress{
			SID:        sid,
			Alias:      alias,
			Status:     status,
			CurValue:   cur,
			LimitValue: limit,
			AwardName:  awardName,
			AwardCount: awardCount,
		})
	}
	return out
}

// ParseTaskProgressPayload parses the JSON body returned by /x/task/totalv2.
func ParseTaskProgressPayload(payload map[string]any) ([]TaskProgress, error) {
	if toInt64(payload["code"]) != 0 {
		return nil, fmt.Errorf("查询任务进度失败: %v", payload["message"])
	}
	var taskList []any
	switch data := payload["data"].(type) {
	case []any:
		taskList = data
	case map[string]any:
		if arr, ok := data["list"].([]any); ok {
			taskList = arr
		} else if arr, ok := data["tasks"].([]any); ok {
			taskList = arr
		}
	}
	progresses := make([]TaskProgress, 0, len(taskList))
	for _, raw := range taskList {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		taskID := ""
		if v := firstPresent(item, "task_id", "sid", "id"); v != nil {
			taskID = fmt.Sprint(v)
		}
		taskName := taskID
		if v := firstPresent(item, "task_name", "name", "title", "alias"); v != nil {
			taskName = fmt.Sprint(v)
		}
		status := int(coerceFloat(firstPresent(item, "task_status", "status")))
		cur, limit := extractIndicatorValues(item["indicators"])
		checkpoints := parseTaskCheckpoints(item["check_points"])
		if len(checkpoints) == 0 {
			checkpoints = parseTaskCheckpoints(item["accumulative_check_points"])
		}
		if limit <= 0 {
			limit = coerceFloat(firstPresent(item, "limit", "target", "total"))
		}
		if cur <= 0 {
			cur = coerceFloat(firstPresent(item, "cur_value", "cur", "progress"))
		}
		if limit <= 0 && len(checkpoints) > 0 {
			best := checkpoints[0]
			for _, cp := range checkpoints[1:] {
				if cp.LimitValue > best.LimitValue {
					best = cp
				}
			}
			cur = best.CurValue
			limit = best.LimitValue
		}
		progresses = append(progresses, TaskProgress{
			TaskID:        taskID,
			TaskName:      taskName,
			Status:        status,
			CurValue:      cur,
			LimitValue:    limit,
			CheckPoints:   checkpoints,
			TaskType:      int(coerceFloat(item["task_type"])),
			StatisticType: int(coerceFloat(item["statistic_type"])),
			PeriodType:    int(coerceFloat(item["period_type"])),
			AwardType:     int(coerceFloat(item["award_type"])),
			CanEdit:       int(coerceFloat(item["can_edit"])),
			IsNeedPolling: int(coerceFloat(item["is_need_polling"])),
		})
	}
	return progresses, nil
}
