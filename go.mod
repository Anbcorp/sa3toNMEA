module github.com/Anbcorp/sa3toNMEA

go 1.23

toolchain go1.23.4

replace github.com/Anbcorp/sa_nmea => ../sa_nmea

require github.com/Anbcorp/sa_nmea v0.0.0-20241130163450-0a1fbf69bf92

require github.com/tidwall/geodesic v1.52.4

require (
	github.com/PuerkitoBio/goquery v1.10.0 // indirect
	github.com/andybalholm/cascadia v1.3.2 // indirect
	golang.org/x/net v0.29.0 // indirect
)
