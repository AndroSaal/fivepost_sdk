package entity

type Warehouse struct {
	ID              string
	Name            string
	CountryID       string
	RegionCode      int
	FederalDistrict string
	Region          string
	ZipCode         string
	City            string
	Street          string
	House           string
	Latitude        string
	Longitude       string
	Phone           string
	TimeZone        string
	WorkingDays     []WorkingDay
}

func (w *Warehouse) APIPayload() map[string]any {
	coords := ""
	if w.Latitude != "" || w.Longitude != "" {
		coords = w.Latitude + ", " + w.Longitude
	}
	m := map[string]any{
		"name":               w.Name,
		"countryId":          w.CountryID,
		"regionCode":         w.RegionCode,
		"federalDistrict":    w.FederalDistrict,
		"region":             w.Region,
		"index":              w.ZipCode,
		"city":               w.City,
		"street":             w.Street,
		"houseNumber":        w.House,
		"coordinates":        coords,
		"contactPhoneNumber": w.Phone,
		"timeZone":           w.TimeZone,
		"partnerLocationId":  w.ID,
	}
	if len(w.WorkingDays) > 0 {
		wt := make([]map[string]any, 0, len(w.WorkingDays))
		for _, d := range w.WorkingDays {
			wt = append(wt, map[string]any{
				"day":      d.Day,
				"timeFrom": d.TimeFrom,
				"timeTill": d.TimeTill,
			})
		}
		m["workingTime"] = wt
	}
	return m
}
