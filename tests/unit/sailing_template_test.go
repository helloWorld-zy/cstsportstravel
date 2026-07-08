package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestSailingTemplate_BasicGeneration tests generating sailing instances from a template.
// Template defines a repeatable route pattern (e.g., "weekly 5-day route").
func TestSailingTemplate_BasicGeneration(t *testing.T) {
	// Template: 5-day route, departing every Saturday from 2026-09-01 to 2026-10-31
	template := SailingTemplate{
		RouteName:      "5晚冲绳航线",
		DeparturePort:  "上海",
		ArrivalPort:    "上海",
		DurationDays:   5,
		RepeatInterval: 7,                                           // weekly
		StartDate:      time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC), // first Saturday
		EndDate:        time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC),
	}

	instances := GenerateFromTemplate(template)

	// Should generate ~9 instances (Sep 5, 12, 19, 26, Oct 3, 10, 17, 24, 31)
	assert.GreaterOrEqual(t, len(instances), 8, "should generate at least 8 weekly instances")
	assert.LessOrEqual(t, len(instances), 10, "should not exceed 10 instances")

	for _, inst := range instances {
		assert.Equal(t, template.DurationDays, inst.DurationDays)
		assert.Equal(t, template.DeparturePort, inst.DeparturePort)
		assert.Equal(t, template.ArrivalPort, inst.ArrivalPort)
		assert.Equal(t, inst.DepartureDate.AddDate(0, 0, template.DurationDays), inst.ReturnDate)
	}
}

// TestSailingTemplate_DateCalculation tests that departure and return dates are correct.
func TestSailingTemplate_DateCalculation(t *testing.T) {
	template := SailingTemplate{
		RouteName:      "3晚日本航线",
		DeparturePort:  "上海",
		ArrivalPort:    "上海",
		DurationDays:   3,
		RepeatInterval: 14, // bi-weekly
		StartDate:      time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		EndDate:        time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
	}

	instances := GenerateFromTemplate(template)

	// Should generate: Sep 1, Sep 15, Sep 29
	assert.Len(t, instances, 3)

	// First instance
	assert.Equal(t, time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), instances[0].DepartureDate)
	assert.Equal(t, time.Date(2026, 9, 4, 0, 0, 0, 0, time.UTC), instances[0].ReturnDate)

	// Second instance
	assert.Equal(t, time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC), instances[1].DepartureDate)
	assert.Equal(t, time.Date(2026, 9, 18, 0, 0, 0, 0, time.UTC), instances[1].ReturnDate)
}

// TestSailingTemplate_PortInheritance tests that ports of call are inherited from template.
func TestSailingTemplate_PortInheritance(t *testing.T) {
	templatePorts := []PortTemplate{
		{PortOrder: 1, PortName: "上海吴淞口", Country: "中国", StopType: "port_day"},
		{PortOrder: 2, PortName: "海上航行", Country: "", StopType: "sea_day"},
		{PortOrder: 3, PortName: "那霸", Country: "日本", StopType: "port_day"},
		{PortOrder: 4, PortName: "海上航行", Country: "", StopType: "sea_day"},
		{PortOrder: 5, PortName: "上海吴淞口", Country: "中国", StopType: "port_day"},
	}

	template := SailingTemplate{
		RouteName:      "5晚冲绳航线",
		DeparturePort:  "上海",
		ArrivalPort:    "上海",
		DurationDays:   5,
		RepeatInterval: 7,
		StartDate:      time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC),
		EndDate:        time.Date(2026, 9, 11, 0, 0, 0, 0, time.UTC), // before next Saturday
		PortsOfCall:    templatePorts,
	}

	instances := GenerateFromTemplate(template)
	assert.Len(t, instances, 1)

	// Verify ports are inherited
	assert.Len(t, instances[0].PortsOfCall, 5)
	for i, port := range instances[0].PortsOfCall {
		assert.Equal(t, templatePorts[i].PortName, port.PortName)
		assert.Equal(t, templatePorts[i].Country, port.Country)
		assert.Equal(t, templatePorts[i].StopType, port.StopType)
	}
}

// TestSailingTemplate_SailingNumberGeneration tests unique sailing number generation.
func TestSailingTemplate_SailingNumberGeneration(t *testing.T) {
	template := SailingTemplate{
		RouteName:      "5晚冲绳航线",
		DeparturePort:  "上海",
		ArrivalPort:    "上海",
		DurationDays:   5,
		RepeatInterval: 7,
		StartDate:      time.Date(2026, 9, 5, 0, 0, 0, 0, time.UTC),
		EndDate:        time.Date(2026, 10, 3, 0, 0, 0, 0, time.UTC),
	}

	instances := GenerateFromTemplate(template)

	// All sailing numbers should be unique
	seen := make(map[string]bool)
	for _, inst := range instances {
		assert.NotEmpty(t, inst.SailingNumber, "sailing number should not be empty")
		assert.False(t, seen[inst.SailingNumber], "sailing number should be unique: %s", inst.SailingNumber)
		seen[inst.SailingNumber] = true
	}
}

// --- Helper types and functions for template generation tests ---

type SailingTemplate struct {
	RouteName      string
	DeparturePort  string
	ArrivalPort    string
	DurationDays   int
	RepeatInterval int // days between departures
	StartDate      time.Time
	EndDate        time.Time
	PortsOfCall    []PortTemplate
}

type PortTemplate struct {
	PortOrder int
	PortName  string
	Country   string
	StopType  string
}

type SailingInstance struct {
	SailingNumber string
	RouteName     string
	DeparturePort string
	ArrivalPort   string
	DepartureDate time.Time
	ReturnDate    time.Time
	DurationDays  int
	PortsOfCall   []PortTemplate
}

func GenerateFromTemplate(tmpl SailingTemplate) []SailingInstance {
	var instances []SailingInstance
	date := tmpl.StartDate
	seq := 1

	for !date.After(tmpl.EndDate) {
		returnDate := date.AddDate(0, 0, tmpl.DurationDays)
		sailingNumber := "TPL" + date.Format("20060102") + "-" + string(rune('0'+seq))

		instance := SailingInstance{
			SailingNumber: sailingNumber,
			RouteName:     tmpl.RouteName,
			DeparturePort: tmpl.DeparturePort,
			ArrivalPort:   tmpl.ArrivalPort,
			DepartureDate: date,
			ReturnDate:    returnDate,
			DurationDays:  tmpl.DurationDays,
			PortsOfCall:   tmpl.PortsOfCall, // inherited from template
		}

		instances = append(instances, instance)
		date = date.AddDate(0, 0, tmpl.RepeatInterval)
		seq++
	}

	return instances
}
