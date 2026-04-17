// Package domain defines the core data types for the application.
package domain

import "encoding/xml"

type NeoFeed struct {
	ElementCount int                `json:"element_count" xml:"element_count"`
	Links        Links              `json:"links" xml:"links"`
	Objects      map[string][]NeoObject `json:"near_earth_objects" xml:"-"`
}

type Links struct {
	Self string `json:"self" xml:"self"`
	Next string `json:"next,omitempty" xml:"next,omitempty"`
	Prev string `json:"prev,omitempty" xml:"prev,omitempty"`
}

type NeoObject struct {
	ID                 string             `json:"id" xml:"id"`
	NeoReferenceID     string             `json:"neo_reference_id" xml:"neo_reference_id"`
	Name               string             `json:"name" xml:"name"`
	AbsoluteMagnitude  float64            `json:"absolute_magnitude_h" xml:"absolute_magnitude_h"`
	IsPotentiallyHazardous bool           `json:"is_potentially_hazardous_asteroid" xml:"is_potentially_hazardous"`
	EstimatedDiameter  EstimatedDiameter  `json:"estimated_diameter" xml:"estimated_diameter"`
	CloseApproachData  []CloseApproach    `json:"close_approach_data" xml:"close_approach_data>close_approach"`
	OrbitalData        *OrbitalData       `json:"orbital_data,omitempty" xml:"orbital_data,omitempty"`
}

type EstimatedDiameter struct {
	Kilometers DiameterRange `json:"kilometers" xml:"kilometers"`
	Meters     DiameterRange `json:"meters" xml:"meters"`
	Miles      DiameterRange `json:"miles" xml:"miles"`
	Feet       DiameterRange `json:"feet" xml:"feet"`
}

type DiameterRange struct {
	Min float64 `json:"estimated_diameter_min" xml:"min"`
	Max float64 `json:"estimated_diameter_max" xml:"max"`
}

type CloseApproach struct {
	Date             string       `json:"close_approach_date" xml:"date"`
	FullDate         string       `json:"close_approach_date_full" xml:"full_date"`
	EpochUnix        int64        `json:"epoch_date_close_approach" xml:"epoch"`
	RelativeVelocity Velocity     `json:"relative_velocity" xml:"relative_velocity"`
	MissDistance     MissDistance  `json:"miss_distance" xml:"miss_distance"`
	OrbitingBody     string       `json:"orbiting_body" xml:"orbiting_body"`
}

type Velocity struct {
	KmPerSecond  string `json:"kilometers_per_second" xml:"km_per_second"`
	KmPerHour    string `json:"kilometers_per_hour" xml:"km_per_hour"`
	MilesPerHour string `json:"miles_per_hour" xml:"miles_per_hour"`
}

type MissDistance struct {
	Astronomical string `json:"astronomical" xml:"astronomical"`
	Lunar        string `json:"lunar" xml:"lunar"`
	Kilometers   string `json:"kilometers" xml:"kilometers"`
	Miles        string `json:"miles" xml:"miles"`
}

type OrbitalData struct {
	OrbitID                string `json:"orbit_id" xml:"orbit_id"`
	FirstObservationDate   string `json:"first_observation_date" xml:"first_observation_date"`
	LastObservationDate    string `json:"last_observation_date" xml:"last_observation_date"`
	Eccentricity           string `json:"eccentricity" xml:"eccentricity"`
	SemiMajorAxis          string `json:"semi_major_axis" xml:"semi_major_axis"`
	Inclination            string `json:"inclination" xml:"inclination"`
	OrbitalPeriod          string `json:"orbital_period" xml:"orbital_period"`
	PerihelionDistance     string `json:"perihelion_distance" xml:"perihelion_distance"`
	AphelionDistance       string `json:"aphelion_distance" xml:"aphelion_distance"`
}

// NeoList is a flat list of NEO objects used by our own services.
type NeoList struct {
	XMLName xml.Name    `json:"-" xml:"neo_list"`
	Count   int         `json:"count" xml:"count"`
	Objects []NeoObject `json:"objects" xml:"object"`
}
