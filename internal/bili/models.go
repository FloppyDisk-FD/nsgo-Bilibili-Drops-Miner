package bili

// LiveRoomInfo holds metadata required to enter and heartbeat a live room.
type LiveRoomInfo struct {
	RoomID       int
	RUID         int64
	ParentAreaID int
	AreaID       int
	LiveStatus   int
}

// LiveWatchTime holds the room owner's GuardActive watch time reported by Bilibili.
type LiveWatchTime struct {
	RoomID    int
	RUID      int64
	WatchTime int64
	RUsername string
}

// LiveTraceSession tracks the evolving state of one x25Kn heartbeat session.
type LiveTraceSession struct {
	RoomID            int
	RUID              int64
	ParentAreaID      int
	AreaID            int
	SeqID             int
	ETS               int64
	HeartbeatInterval int
	SecretKey         string
	SecretRule        []int
}

// TaskCheckpointProgress represents one milestone/checkpoint under a parent task.
type TaskCheckpointProgress struct {
	SID        string
	Alias      string
	Status     int
	CurValue   float64
	LimitValue float64
	AwardName  string
	AwardCount float64
}

// IsCompleted reports whether this checkpoint reached its target or terminal status.
func (c TaskCheckpointProgress) IsCompleted() bool {
	if c.LimitValue > 0 {
		return c.CurValue >= c.LimitValue
	}
	return c.Status == 3 || c.Status == 6
}

// TaskProgress represents a Bilibili task from /x/task/totalv2.
type TaskProgress struct {
	TaskID        string
	TaskName      string
	Status        int
	CurValue      float64
	LimitValue    float64
	CheckPoints   []TaskCheckpointProgress
	TaskType      int
	StatisticType int
	PeriodType    int
	AwardType     int
	CanEdit       int
	IsNeedPolling int
}

// IsCompleted reports whether this task reached its target or terminal status.
func (t TaskProgress) IsCompleted() bool {
	if t.LimitValue > 0 {
		return t.CurValue >= t.LimitValue
	}
	return t.Status == 3 || t.Status == 6
}

// MissionRewardInfo describes one claimable or already-claimed mission reward.
type MissionRewardInfo struct {
	TaskID     string
	TaskName   string
	Status     int
	Message    string
	ActID      string
	ActName    string
	RewardName string
}

// IsClaimable reports whether status == 0.
func (m MissionRewardInfo) IsClaimable() bool { return m.Status == 0 }

// IsClaimed reports whether status == 6.
func (m MissionRewardInfo) IsClaimed() bool { return m.Status == 6 }

// MissionRewardClaimResult holds the outcome of claiming one mission reward.
type MissionRewardClaimResult struct {
	TaskID     string
	TaskName   string
	RewardName string
	Status     int
	Message    string
	Success    bool
	Skipped    bool
	Code       string
	HasCode    bool
}

// TaskGroup represents a discovered group of drop task IDs from a live room page.
type TaskGroup struct {
	Label   string
	TaskIDs []string
	Active  bool
}

// SelfInfo represents the authenticated user identity returned by /x/web-interface/nav.
type SelfInfo struct {
	LoggedIn bool
	UID      int64
	UName    string
}
