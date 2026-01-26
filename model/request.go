package model

type StationData struct {
	ID        string    `json:"id"`
	Location  Location  `json:"location"`
	Batteries []Battery `json:"batteries"`
}

type Location struct {
	Latitude  float32 `json:"latitude"`
	Longitude float32 `json:"longitude"`
}

type Battery struct {
	IsReserved bool    `json:"isReserved"`
	Voltage    float32 `json:"voltage"`
	Current    float32 `json:"current"`
	Soc        float32 `json:"soc"`
	Temp       float32 `json:"temp"`
	SlotNumber int     `json:"slotNumber"`
}

type Notification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}
