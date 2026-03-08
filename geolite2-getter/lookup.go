//go:build ignore

package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/oschwald/maxminddb-golang"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: lookup <ip-address>")
		os.Exit(1)
	}

	ipStr := os.Args[1]
	ip := net.ParseIP(ipStr)
	if ip == nil {
		log.Fatalf("Invalid IP address: %s", ipStr)
	}

	dbDir := "db"
	if dir := os.Getenv("DB_DIR"); dir != "" {
		dbDir = dir
	}

	fmt.Printf("IP: %s\n\n", ipStr)

	lookupCity(dbDir, ip)
	lookupASN(dbDir, ip)
}

func lookupCity(dbDir string, ip net.IP) {
	cityDB := dbDir + "/GeoLite2-City.mmdb"

	reader, err := maxminddb.Open(cityDB)
	if err != nil {
		log.Printf("City DB not found: %v", err)
		return
	}
	defer reader.Close()

	var record struct {
		City struct {
			Names map[string]string `maxminddb:"names"`
		} `maxminddb:"city"`
		Country struct {
			Names map[string]string `maxminddb:"names"`
		} `maxminddb:"country"`
		Subdivisions []struct {
			Names map[string]string `maxminddb:"names"`
		} `maxminddb:"subdivisions"`
	}

	err = reader.Lookup(ip, &record)
	if err != nil {
		log.Printf("City lookup failed: %v", err)
		return
	}

	if record.Country.Names["en"] != "" {
		fmt.Printf("Country: %s\n", record.Country.Names["en"])
	}
	if len(record.Subdivisions) > 0 && record.Subdivisions[0].Names["en"] != "" {
		fmt.Printf("Region: %s\n", record.Subdivisions[0].Names["en"])
	}
	if record.City.Names["en"] != "" {
		fmt.Printf("City: %s\n", record.City.Names["en"])
	}
}

func lookupASN(dbDir string, ip net.IP) {
	asnDB := dbDir + "/GeoLite2-ASN.mmdb"

	reader, err := maxminddb.Open(asnDB)
	if err != nil {
		log.Printf("ASN DB not found: %v", err)
		return
	}
	defer reader.Close()

	var record struct {
		AutonomousSystemNumber       uint   `maxminddb:"autonomous_system_number"`
		AutonomousSystemOrganization string `maxminddb:"autonomous_system_organization"`
	}

	err = reader.Lookup(ip, &record)
	if err != nil {
		log.Printf("ASN lookup failed: %v", err)
		return
	}

	if record.AutonomousSystemNumber > 0 {
		fmt.Printf("ASN: AS%d\n", record.AutonomousSystemNumber)
	}
	if record.AutonomousSystemOrganization != "" {
		fmt.Printf("Org: %s\n", record.AutonomousSystemOrganization)
	}
}
