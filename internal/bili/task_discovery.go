package bili

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

// FetchLiveTaskGroups downloads the live room's static HTML and extracts drop task groups.
func FetchLiveTaskGroups(ctx context.Context, httpClient *http.Client, roomID int) ([]TaskGroup, error) {
	if roomID <= 0 {
		return nil, errors.New("room_id must be greater than zero")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://live.bilibili.com/%d", roomID), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Referer", "https://live.bilibili.com/")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if err := checkStatus(resp, http.MethodGet); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	return ExtractBiliLiveTaskGroups(string(body)), nil
}

// extractJSONObjectAfterMarker extracts and parses a balanced JSON object following marker.
func extractJSONObjectAfterMarker(raw, marker string) (map[string]any, error) {
	idx := strings.Index(raw, marker)
	if idx < 0 {
		return nil, fmt.Errorf("未找到标记: %s", marker)
	}
	start := strings.IndexByte(raw[idx+len(marker):], '{')
	if start < 0 {
		return nil, fmt.Errorf("标记后未找到 JSON 对象: %s", marker)
	}
	start += idx + len(marker)

	depth := 0
	inString := false
	escape := false
	end := -1
	for i := start; i < len(raw); i++ {
		ch := raw[i]
		if inString {
			if escape {
				escape = false
			} else if ch == '\\' {
				escape = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				end = i + 1
			}
		}
		if end > start {
			break
		}
	}
	if end <= start {
		return nil, fmt.Errorf("标记后的 JSON 对象不完整: %s", marker)
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw[start:end]), &obj); err != nil {
		return nil, err
	}
	return obj, nil
}

type posBox struct {
	left, top float64
}

func taskGroupPosition(boxes []any, idx int) (posBox, bool) {
	if idx < 0 || idx >= len(boxes) {
		return posBox{}, false
	}
	m, ok := boxes[idx].(map[string]any)
	if !ok {
		return posBox{}, false
	}
	left, lok := m["left"].(float64)
	top, tok := m["top"].(float64)
	if !lok || !tok {
		return posBox{}, false
	}
	return posBox{left: left, top: top}, true
}

func isSamePanelColumn(prev, cur posBox, okPrev, okCur bool) bool {
	if !okPrev || !okCur {
		return false
	}
	return math.Abs(prev.top-cur.top) <= 10 && math.Abs(prev.left-cur.left) >= 200
}

func partitionTaskGroupIndexes(taskGroups, panels, posBoxes []any) [][]int {
	if len(panels) == 0 {
		return nil
	}
	if len(taskGroups) <= len(panels) {
		out := make([][]int, len(taskGroups))
		for i := range taskGroups {
			out[i] = []int{i}
		}
		return out
	}
	var blocks [][]int
	for i := range taskGroups {
		prev, okPrev := taskGroupPosition(posBoxes, i-1)
		cur, okCur := taskGroupPosition(posBoxes, i)
		if len(blocks) > 0 && isSamePanelColumn(prev, cur, okPrev, okCur) {
			blocks[len(blocks)-1] = append(blocks[len(blocks)-1], i)
			continue
		}
		blocks = append(blocks, []int{i})
	}
	if len(blocks) == len(panels) {
		return blocks
	}
	count := min(len(panels)-1, len(taskGroups))
	partitioned := make([][]int, 0, len(panels))
	for i := range count {
		partitioned = append(partitioned, []int{i})
	}
	if count < len(taskGroups) {
		rest := make([]int, 0, len(taskGroups)-count)
		for i := count; i < len(taskGroups); i++ {
			rest = append(rest, i)
		}
		partitioned = append(partitioned, rest)
	}
	return partitioned
}

func extractTaskIDsFromTaskGroup(group map[string]any, seen map[string]struct{}) []string {
	rawList, _ := group["tasklist"].([]any)
	var ids []string
	for _, raw := range rawList {
		task, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		taskID := ""
		if v := task["taskId"]; v != nil {
			taskID = strings.TrimSpace(fmt.Sprint(v))
		}
		if taskID == "" {
			continue
		}
		if _, dup := seen[taskID]; dup {
			continue
		}
		seen[taskID] = struct{}{}
		ids = append(ids, taskID)
	}
	return ids
}

func collectEvaComponentProps(node any, state map[string][]any) {
	switch v := node.(type) {
	case []any:
		for _, item := range v {
			collectEvaComponentProps(item, state)
		}
	case map[string]any:
		if typ, _ := v["type"].(string); typ == "Component" {
			if name, ok := v["name"].(string); ok {
				if props, ok := v["props"].(map[string]any); ok {
					state[name] = append(state[name], props)
				}
			}
		}
		if slots, ok := v["slots"].([]any); ok {
			for _, rawSlot := range slots {
				if slot, ok := rawSlot.(map[string]any); ok {
					collectEvaComponentProps(slot["children"], state)
				}
			}
		}
	}
}

func findEvaComponents(node any, name string, stopAt map[string]bool, descendIntoMatches bool) []map[string]any {
	var matches []map[string]any
	switch v := node.(type) {
	case []any:
		for _, item := range v {
			matches = append(matches, findEvaComponents(item, name, stopAt, descendIntoMatches)...)
		}
	case map[string]any:
		nodeType, _ := v["type"].(string)
		nodeName, _ := v["name"].(string)
		if nodeType == "Component" && nodeName == name {
			matches = append(matches, v)
			if !descendIntoMatches {
				return matches
			}
		}
		if nodeType == "Component" && stopAt[nodeName] {
			return matches
		}
		if children, ok := v["children"].([]any); ok {
			matches = append(matches, findEvaComponents(children, name, stopAt, descendIntoMatches)...)
		}
		if slots, ok := v["slots"].([]any); ok {
			for _, rawSlot := range slots {
				if slot, ok := rawSlot.(map[string]any); ok {
					matches = append(matches, findEvaComponents(slot["children"], name, stopAt, descendIntoMatches)...)
				}
			}
		}
	}
	return matches
}

func taskGroupLabel(panel map[string]any, index int) string {
	tabItem, _ := panel["tabItem"].(map[string]any)
	tabProps, _ := tabItem["tabItemProps"].(map[string]any)
	actProps, _ := tabItem["activatedTabItemProps"].(map[string]any)
	tabText, _ := tabProps["textContent"].(map[string]any)
	actText, _ := actProps["textContent"].(map[string]any)
	if s, ok := tabText["content"].(string); ok && strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	if s, ok := actText["content"].(string); ok && strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	return fmt.Sprintf("任务组 %d", index+1)
}

func extractTaskGroupsFromEvaLayerTree(layerTree any) []TaskGroup {
	var groups []TaskGroup
	tabsComps := findEvaComponents(layerTree, "EvaTabs", nil, true)
	stopPanel := map[string]bool{"EvaTabs": true}
	stopTask := map[string]bool{"EvaTabs": true, "EvaTabs.Panel": true}

	for _, tabs := range tabsComps {
		tabsProps, _ := tabs["props"].(map[string]any)
		activePanelID := ""
		if v := tabsProps["activatedTabPanelId"]; v != nil {
			activePanelID = fmt.Sprint(v)
		}
		panels := findEvaComponents(tabs["slots"], "EvaTabs.Panel", stopPanel, false)
		for i, panelComp := range panels {
			panel, ok := panelComp["props"].(map[string]any)
			if !ok {
				continue
			}
			var ids []string
			seen := make(map[string]struct{})
			taskComps := findEvaComponents(panelComp["slots"], "EraTasklistPc", stopTask, false)
			for _, tc := range taskComps {
				if props, ok := tc["props"].(map[string]any); ok {
					ids = append(ids, extractTaskIDsFromTaskGroup(props, seen)...)
				}
			}
			if len(ids) == 0 {
				continue
			}
			panelID := ""
			if v := panel["id"]; v != nil {
				panelID = fmt.Sprint(v)
			}
			groups = append(groups, TaskGroup{
				Label:   taskGroupLabel(panel, i),
				TaskIDs: ids,
				Active:  panelID == activePanelID,
			})
		}
	}
	return groups
}

func extractTaskGroupsFromFlatTasklists(layerTree any) []TaskGroup {
	var ids []string
	seen := make(map[string]struct{})
	for _, comp := range findEvaComponents(layerTree, "EraTasklistPc", nil, true) {
		if props, ok := comp["props"].(map[string]any); ok {
			ids = append(ids, extractTaskIDsFromTaskGroup(props, seen)...)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return []TaskGroup{{Label: "直播间任务", TaskIDs: ids, Active: true}}
}

func extractTaskGroupsFromState(state map[string][]any) []TaskGroup {
	taskGroups := state["EraTasklistPc"]
	posBoxes := state["EvaPositionBox"]
	panels := state["EvaTabs.Panel"]
	tabs := state["EvaTabs"]

	if len(panels) == 0 {
		var ids []string
		seen := make(map[string]struct{})
		for _, tg := range taskGroups {
			if m, ok := tg.(map[string]any); ok {
				ids = append(ids, extractTaskIDsFromTaskGroup(m, seen)...)
			}
		}
		if len(ids) == 0 {
			return nil
		}
		return []TaskGroup{{Label: "直播间任务", TaskIDs: ids, Active: true}}
	}

	activePanelID := ""
	if len(tabs) > 0 {
		if m, ok := tabs[0].(map[string]any); ok && m["activatedTabPanelId"] != nil {
			activePanelID = fmt.Sprint(m["activatedTabPanelId"])
		}
	}

	part := partitionTaskGroupIndexes(taskGroups, panels, posBoxes)
	var groups []TaskGroup
	for i, rawPanel := range panels {
		panel, ok := rawPanel.(map[string]any)
		if !ok || i >= len(part) {
			continue
		}
		panelID := ""
		if panel["id"] != nil {
			panelID = fmt.Sprint(panel["id"])
		}
		var ids []string
		seen := make(map[string]struct{})
		for _, tgIdx := range part[i] {
			if tgIdx >= len(taskGroups) {
				continue
			}
			if tg, ok := taskGroups[tgIdx].(map[string]any); ok {
				ids = append(ids, extractTaskIDsFromTaskGroup(tg, seen)...)
			}
		}
		if len(ids) == 0 {
			continue
		}
		groups = append(groups, TaskGroup{
			Label:   taskGroupLabel(panel, i),
			TaskIDs: ids,
			Active:  panelID == activePanelID,
		})
	}
	return groups
}

func stateFromRawObject(raw map[string]any) map[string][]any {
	out := make(map[string][]any, len(raw))
	for k, v := range raw {
		if arr, ok := v.([]any); ok {
			out[k] = arr
		}
	}
	return out
}

// ExtractBiliLiveTaskGroups parses drop task groups from a Bilibili live room HTML page.
func ExtractBiliLiveTaskGroups(pageHTML string) []TaskGroup {
	if pageData, err := extractJSONObjectAfterMarker(pageHTML, "window.__BILIACT_EVAPAGEDATA__ ="); err == nil {
		if layerTree, ok := pageData["layerTree"]; ok && layerTree != nil {
			if groups := extractTaskGroupsFromEvaLayerTree(layerTree); len(groups) > 0 {
				return groups
			}
			evaState := make(map[string][]any)
			collectEvaComponentProps(layerTree, evaState)
			if groups := extractTaskGroupsFromState(evaState); len(groups) > 0 {
				return groups
			}
			if groups := extractTaskGroupsFromFlatTasklists(layerTree); len(groups) > 0 {
				return groups
			}
		}
	}
	stateRaw, err := extractJSONObjectAfterMarker(pageHTML, "window.__initialState =")
	if err != nil {
		return nil
	}
	return extractTaskGroupsFromState(stateFromRawObject(stateRaw))
}
