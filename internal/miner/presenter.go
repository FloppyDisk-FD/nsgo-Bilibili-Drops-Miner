package miner

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/bili"
)

const barWidth = 20

var durationTaskRe = regexp.MustCompile(`^(.+?)\d+分钟$`)

// FormatSecondsZH formats seconds in Chinese (e.g. "1小时02分03秒", "3分05秒", "12秒").
func FormatSecondsZH(totalSeconds int64) string {
	if totalSeconds < 0 {
		totalSeconds = 0
	}
	hours := totalSeconds / 3600
	rem := totalSeconds % 3600
	minutes := rem / 60
	seconds := rem % 60
	if hours > 0 {
		return fmt.Sprintf("%d小时%02d分%02d秒", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%d分%02d秒", minutes, seconds)
	}
	return fmt.Sprintf("%d秒", seconds)
}

// FormatLiveWatchTimeProgress formats GuardActive deltas relative to baselines.
func FormatLiveWatchTimeProgress(watchTimes []bili.LiveWatchTime, baselines map[int]int64) string {
	if len(watchTimes) == 0 {
		return "本次预估观看时长: 无数据"
	}
	type part struct {
		label string
		dur   string
	}
	parts := make([]part, 0, len(watchTimes))
	for _, item := range watchTimes {
		base, ok := baselines[item.RoomID]
		if !ok {
			base = item.WatchTime
		}
		elapsed := item.WatchTime - base
		if elapsed < 0 {
			elapsed = 0
		}
		label := fmt.Sprintf("房间 %d", item.RoomID)
		if item.RUsername != "" {
			label = fmt.Sprintf("%s，%s", label, item.RUsername)
		}
		parts = append(parts, part{label: label, dur: FormatSecondsZH(elapsed)})
	}
	if len(parts) == 1 {
		return fmt.Sprintf("本次预估观看时长: %s (%s)", parts[0].dur, parts[0].label)
	}
	segs := make([]string, len(parts))
	for i, p := range parts {
		segs[i] = p.label + ": " + p.dur
	}
	return "本次预估观看时长: " + strings.Join(segs, " | ")
}

func formatTaskNum(v float64) string {
	if v == math.Trunc(v) && !math.IsInf(v, 0) && !math.IsNaN(v) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// ProgressPercent computes clamped integer progress percentage (0–100).
func ProgressPercent(cur, limit float64) int {
	if limit <= 0 {
		return 0
	}
	p := int(cur / limit * 100)
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			continue
		}
		if isWideRune(r) {
			w += 2
		} else {
			w++
		}
	}
	return w
}

func isWideRune(r rune) bool {
	return (r >= 0x1100 && r <= 0x115F) ||
		(r >= 0x2E80 && r <= 0xA4CF) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE10 && r <= 0xFE6F) ||
		(r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		(r >= 0x20000 && r <= 0x2FFFD) ||
		(r >= 0x30000 && r <= 0x3FFFD)
}

func padDisplay(s string, width int) string {
	diff := width - displayWidth(s)
	if diff <= 0 {
		return s
	}
	return s + strings.Repeat(" ", diff)
}

func progressBar(pct int) string {
	filled := barWidth * pct / 100
	return "[" + strings.Repeat("#", filled) + strings.Repeat("-", barWidth-filled) + "]"
}

func statusText(status int, completed bool, pct int) string {
	if status == 6 {
		return "✔ 已领取"
	}
	if completed {
		return "✔ 完成"
	}
	return fmt.Sprintf("%3d%%", pct)
}

func shortID(id string) string {
	id = strings.TrimSpace(id)
	if len(id) <= 4 {
		return id
	}
	return id[len(id)-4:]
}

func labelWithID(name, id string) string {
	label := strings.TrimSpace(name)
	if label == "" {
		label = strings.TrimSpace(id)
	}
	if label == "" {
		label = "未命名任务"
	}
	if sid := shortID(id); sid != "" {
		return label + " [" + sid + "]"
	}
	return label
}

func sameNumber(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func hasMeaningfulCheckpoints(t bili.TaskProgress) bool {
	if len(t.CheckPoints) > 1 {
		return true
	}
	if len(t.CheckPoints) == 0 {
		return false
	}
	cp := t.CheckPoints[0]
	alias := strings.TrimSpace(cp.Alias)
	name := strings.TrimSpace(t.TaskName)
	return (alias != "" && alias != name) ||
		!sameNumber(cp.CurValue, t.CurValue) ||
		!sameNumber(cp.LimitValue, t.LimitValue)
}

func formatAwardInfo(cp bili.TaskCheckpointProgress) string {
	name := strings.TrimSpace(cp.AwardName)
	if name != "" && cp.AwardCount > 0 {
		return fmt.Sprintf("%s x%s", name, formatTaskNum(cp.AwardCount))
	}
	return name
}

type fmtRow struct {
	isProgress bool
	prefix     string
	cur, limit float64
	status     int
	completed  bool
	suffix     string
}

func renderRows(rows []fmtRow) []string {
	prefixW, valW := 0, 0
	for _, r := range rows {
		if !r.isProgress {
			continue
		}
		if w := displayWidth(r.prefix); w > prefixW {
			prefixW = w
		}
		v := formatTaskNum(r.cur) + "/" + formatTaskNum(r.limit)
		if len(v) > valW {
			valW = len(v)
		}
	}
	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		if !r.isProgress {
			lines = append(lines, r.prefix)
			continue
		}
		val := formatTaskNum(r.cur) + "/" + formatTaskNum(r.limit)
		if len(val) < valW {
			val = strings.Repeat(" ", valW-len(val)) + val
		}
		pct := ProgressPercent(r.cur, r.limit)
		line := fmt.Sprintf("%s  %s  %s %s%s", padDisplay(r.prefix, prefixW), val, progressBar(pct), statusText(r.status, r.completed, pct), r.suffix)
		lines = append(lines, line)
	}
	return lines
}

// FormatTaskProgress formats tasks as an aligned ASCII/Unicode progress table.
func FormatTaskProgress(progresses []bili.TaskProgress) string {
	if len(progresses) == 0 {
		return "无任务数据"
	}
	var rows []fmtRow
	type indexedTask struct {
		idx  int
		task bili.TaskProgress
	}
	var flat []indexedTask

	flushFlat := func() {
		if len(flat) == 0 {
			return
		}
		type seqEntry struct {
			isGroup bool
			idx     int
			prefix  string
			task    bili.TaskProgress
		}
		groups := make(map[string][]bili.TaskProgress)
		var seq []seqEntry
		for _, it := range flat {
			if m := durationTaskRe.FindStringSubmatch(it.task.TaskName); len(m) == 2 {
				prefix := m[1]
				if _, exists := groups[prefix]; !exists {
					seq = append(seq, seqEntry{isGroup: true, idx: it.idx, prefix: prefix})
				}
				groups[prefix] = append(groups[prefix], it.task)
				continue
			}
			seq = append(seq, seqEntry{idx: it.idx, task: it.task})
		}
		for _, e := range seq {
			if e.isGroup {
				gt := groups[e.prefix]
				if len(gt) > 1 {
					sort.Slice(gt, func(i, j int) bool { return gt[i].LimitValue < gt[j].LimitValue })
					maxCur := 0.0
					for _, t := range gt {
						if t.CurValue > maxCur {
							maxCur = t.CurValue
						}
					}
					rows = append(rows, fmtRow{prefix: fmt.Sprintf("%d. %s (当前: %s 分钟)", e.idx, e.prefix, formatTaskNum(maxCur))})
					for _, t := range gt {
						target := formatTaskNum(t.LimitValue) + "分"
						rows = append(rows, fmtRow{
							isProgress: true,
							prefix:     "   - " + labelWithID(target, t.TaskID),
							cur:        t.CurValue,
							limit:      t.LimitValue,
							status:     t.Status,
							completed:  t.IsCompleted(),
						})
					}
					continue
				}
				t := gt[0]
				rows = append(rows, fmtRow{
					isProgress: true,
					prefix:     fmt.Sprintf("%d. %s", e.idx, labelWithID(t.TaskName, t.TaskID)),
					cur:        t.CurValue,
					limit:      t.LimitValue,
					status:     t.Status,
					completed:  t.IsCompleted(),
				})
				continue
			}
			rows = append(rows, fmtRow{
				isProgress: true,
				prefix:     fmt.Sprintf("%d. %s", e.idx, labelWithID(e.task.TaskName, e.task.TaskID)),
				cur:        e.task.CurValue,
				limit:      e.task.LimitValue,
				status:     e.task.Status,
				completed:  e.task.IsCompleted(),
			})
		}
		flat = flat[:0]
	}

	for i, task := range progresses {
		idx := i + 1
		if hasMeaningfulCheckpoints(task) {
			flushFlat()
			rows = append(rows, fmtRow{
				isProgress: true,
				prefix:     fmt.Sprintf("%d. %s", idx, labelWithID(task.TaskName, task.TaskID)),
				cur:        task.CurValue,
				limit:      task.LimitValue,
				status:     task.Status,
				completed:  task.IsCompleted(),
			})
			for _, cp := range task.CheckPoints {
				award := formatAwardInfo(cp)
				suffix := ""
				if award != "" {
					suffix = "  " + award
				}
				rows = append(rows, fmtRow{
					isProgress: true,
					prefix:     "   - " + labelWithID(cp.Alias, cp.SID),
					cur:        cp.CurValue,
					limit:      cp.LimitValue,
					status:     cp.Status,
					completed:  cp.IsCompleted(),
					suffix:     suffix,
				})
			}
			continue
		}
		flat = append(flat, indexedTask{idx: idx, task: task})
	}
	flushFlat()
	return strings.Join(renderRows(rows), "\n")
}

// CleanRewardMessage normalizes empty/placeholder reward messages.
func CleanRewardMessage(message string, skipped bool) string {
	cleaned := strings.TrimSpace(message)
	if cleaned == "" || cleaned == "0" || cleaned == "查看奖励" {
		if skipped {
			return "当前不可领取"
		}
		return "领取失败"
	}
	return cleaned
}

// FormatRewardClaimResults formats reward claim results as a readable summary.
func FormatRewardClaimResults(results []bili.MissionRewardClaimResult) string {
	if len(results) == 0 {
		return "无可领取任务数据"
	}
	var okCnt, claimedCnt, skipCnt, failCnt int
	for _, r := range results {
		switch {
		case r.Success && r.Skipped:
			claimedCnt++
		case r.Success:
			okCnt++
		case r.Skipped:
			skipCnt++
		default:
			failCnt++
		}
	}
	lines := []string{
		"领取结果",
		fmt.Sprintf("领取成功 %d 个，已领取 %d 个，跳过 %d 个，失败 %d 个", okCnt, claimedCnt, skipCnt, failCnt),
		"",
	}
	for _, r := range results {
		var prefix string
		switch {
		case r.Success && r.Skipped:
			prefix = "已领取"
		case r.Success:
			prefix = "领取成功"
		case r.Skipped:
			prefix = "跳过"
		default:
			prefix = "失败"
		}
		name := r.TaskName
		if name == "" {
			name = r.TaskID
		}
		reward := ""
		if r.RewardName != "" {
			reward = " - " + r.RewardName
		}
		if r.Success {
			lines = append(lines, fmt.Sprintf("[%s] %s%s", prefix, name, reward))
			continue
		}
		msg := CleanRewardMessage(r.Message, r.Skipped)
		if r.HasCode && r.Code != "" && r.Code != "0" {
			msg = fmt.Sprintf("%s (code=%s)", msg, r.Code)
		}
		lines = append(lines, fmt.Sprintf("[%s] %s%s: %s", prefix, name, reward, msg))
	}
	return strings.Join(lines, "\n")
}

// ClassifyAutoClaimTaskIDs partitions concrete checkpoint/task IDs into completed, claimed, and incomplete sets.
func ClassifyAutoClaimTaskIDs(progresses []bili.TaskProgress) (completed, claimed, incomplete map[string]struct{}) {
	completed = make(map[string]struct{})
	claimed = make(map[string]struct{})
	incomplete = make(map[string]struct{})

	for _, task := range progresses {
		type item struct {
			id        string
			status    int
			completed bool
		}
		var items []item
		for _, cp := range task.CheckPoints {
			if sid := strings.TrimSpace(cp.SID); sid != "" {
				items = append(items, item{id: sid, status: cp.Status, completed: cp.IsCompleted()})
			}
		}
		if len(items) == 0 {
			if id := strings.TrimSpace(task.TaskID); id != "" {
				items = append(items, item{id: id, status: task.Status, completed: task.IsCompleted()})
			}
		}
		for _, it := range items {
			switch {
			case it.status == 6:
				claimed[it.id] = struct{}{}
			case it.completed:
				completed[it.id] = struct{}{}
			default:
				incomplete[it.id] = struct{}{}
			}
		}
	}
	return completed, claimed, incomplete
}
