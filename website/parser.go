package website

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	nmea "github.com/Anbcorp/sa_nmea"
	"github.com/PuerkitoBio/goquery"
)

// ParseHTMLTable takes an HTML string and extracts a mapping of names to values from <tr> elements using GoQuery.
func ParseHTMLTable(htmlContent io.ReadCloser, filter []string) (map[string]string, error) {
	result := make(map[string]string)

	// Load the HTML content into a GoQuery document
	doc, err := goquery.NewDocumentFromReader(htmlContent)
	log.Println(doc.Text())
	if err != nil {
		return nil, fmt.Errorf("error parsing HTML with GoQuery: %w", err)
	}

	// Find each <tr> element
	log.Println(doc.Find("tr"))
	doc.Find("tr").Each(func(i int, s *goquery.Selection) {
		log.Println(s.Html())
		// Extract the <td> elements within the <tr>
		tds := s.Find("td").Map(func(i int, sel *goquery.Selection) string {
			return strings.TrimSpace(sel.Text())
		})

		if len(tds) == 2 {
			if len(filter) > 0 {
				if slices.Contains(filter, tds[0]) {
					result[tds[0]] = tds[1]
				}
			} else {
				result[tds[0]] = tds[1]
			}
		}
	})

	return result, nil
}

// ParseHeadingSpeed parse heading and speed like 127°, 13.2 kn
func ParseHeadingSpeed(hdgspd string) (float64, float64, error) {
	re := regexp.MustCompile(`(\d+)°(?:, (\d+(?:\.\d+)*) kn)?`)
	parts := re.FindAllStringSubmatch(hdgspd, -1)
	if len(parts) != 1 {
		return 0, 0, fmt.Errorf("invalid format")
	}

	hdg, _ := strconv.ParseFloat(parts[0][1], 64)
	var spd float64
	if len(parts[0]) > 1 {
		spd, _ = strconv.ParseFloat(parts[0][2], 64)
	}
	return hdg, spd, nil
}

// ParseGPS parses a GPS coordinate string into latitude and longitude.
func ParseGPS(coordinate string) (float64, float64, error) {
	parse := func(degreePart, minutePart string) (float64, error) {
		degrees, err := strconv.ParseFloat(degreePart, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid degrees: %w", err)
		}
		minutes, err := strconv.ParseFloat(minutePart, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid minutes: %w", err)
		}
		return degrees + (minutes / 60), nil
	}

	re := regexp.MustCompile(`([NSEW])(\d+)° (\d+\.\d+)'`)
	parts := re.FindAllStringSubmatch(coordinate, -1)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid coordinate format")
	}

	var latPart, lonPart []string
	if strings.Contains(parts[0][1], "N") || strings.Contains(parts[0][1], "S") {
		latPart = parts[0]
		lonPart = parts[1]
	} else {
		latPart = parts[1]
		lonPart = parts[0]
	}

	// Extract and convert latitude
	latDirection := latPart[1]
	latDegrees := latPart[2]
	latMinutes := latPart[3]
	latitude, err := parse(latDegrees, latMinutes)
	if err != nil {
		return 0, 0, fmt.Errorf("error parsing latitude: %w", err)
	}
	if latDirection == "S" {
		latitude = -latitude
	}

	// Extract and convert longitude
	lonDirection := lonPart[1]
	lonDegrees := lonPart[2]
	lonMinutes := lonPart[3]
	longitude, err := parse(lonDegrees, lonMinutes)
	if err != nil {
		return 0, 0, fmt.Errorf("error parsing longitude: %w", err)
	}
	if lonDirection == "W" {
		longitude = -longitude
	}

	return latitude, longitude, nil
}

// Calculate wind angle to the boat direction
func calculateWA(boatDir float64, windDir float64) float64 {
	twa := windDir - boatDir

	if twa > 180 {
		twa -= 360
	} else if twa < -180 {
		twa += 360
	}

	return twa
}

func GetBoatData() nmea.NMEABoat {
	// Request the HTML page.
	res, err := http.Get("https://sailaway.world/cgi-bin/sailaway3/page.pl?p=boat&nr=29315&nr2=")
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		log.Fatalf("status code error: %d %s", res.StatusCode, res.Status)
	}
	htmlFilter := []string{"Position", "Heading (magnetic)/speed", "Heading (gps)", "GPS course/speed over ground", "True wind direction/speed", "Apparent wind angle/speed"}
	// mapping, err := ParseHTMLTable(strings.NewReader(htmlContent), htmlFilter)
	mapping, err := ParseHTMLTable(res.Body, htmlFilter)
	if err != nil {
		log.Fatal("Error getting boat data:", err)
	}
	fmt.Println(mapping)
	for key, value := range mapping {
		fmt.Printf("%s: %s\n", key, value)
	}
	var b nmea.NMEABoat
	b.Latitude, b.Longitude, _ = ParseGPS(mapping["Position"])
	_, b.Spd, _ = ParseHeadingSpeed(mapping["Heading (magnetic)/speed"])
	b.Hdg, _, _ = ParseHeadingSpeed(mapping["Heading (gps)"])
	b.Cog, b.Sog, _ = ParseHeadingSpeed(mapping["GPS course/speed over ground"])

	var twd, tws float64
	twd, tws, _ = ParseHeadingSpeed(mapping["True wind direction/speed"])
	b.Twa = calculateWA(b.Hdg, twd)
	b.Tws = tws

	var awd, aws float64
	awd, aws, _ = ParseHeadingSpeed(mapping["Apparent wind angle/speed"])
	b.Awa = calculateWA(b.Hdg, awd)
	b.Aws = aws

	fmt.Println(ParseGPS(mapping["Position"]))
	fmt.Println(ParseHeadingSpeed(mapping["Heading (magnetic)/speed"]))
	fmt.Println(ParseHeadingSpeed(mapping["Heading (gps)"]))
	fmt.Println(ParseHeadingSpeed(mapping["GPS course/speed over ground"]))
	fmt.Println(ParseHeadingSpeed(mapping["True wind direction/speed"]))
	fmt.Println(ParseHeadingSpeed(mapping["Apparent wind angle/speed"]))

	return b
}
