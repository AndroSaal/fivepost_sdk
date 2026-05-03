package entity

type WorkingDay struct {
	Day      int    `json:"day"`
	TimeFrom string `json:"timeFrom"`
	TimeTill string `json:"timeTill"`
}
