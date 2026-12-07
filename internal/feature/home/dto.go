package home

// DashboardDTO is the minimal home dashboard payload for the opencarrito.
type DashboardDTO struct {
	OrgName        string `json:"orgName"`
	TodayDate      string `json:"todayDate"`
	ClientCount    int    `json:"clientCount"`
	ShowOnboarding bool   `json:"showOnboarding"`
}
