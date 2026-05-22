package io

import (
	"strconv"
	"strings"

	"sesma.com/internal/client"
)

func NewClientFromCSVLine(uuid string, line string) client.Client {
	fields := strings.Split(line, ",")

	AssetCurrent, _ := strconv.ParseFloat(fields[1], 64)
	LiabCurrent, _ := strconv.ParseFloat(fields[2], 64)
	AssetTotal, _ := strconv.ParseFloat(fields[3], 64)
	UtilCum, _ := strconv.ParseFloat(fields[4], 64)
	EBITDA, _ := strconv.ParseFloat(fields[5], 64)
	MarketPrice, _ := strconv.ParseFloat(fields[6], 64)
	SharesOut, _ := strconv.ParseFloat(fields[7], 64)
	LiabTotal, _ := strconv.ParseFloat(fields[8], 64)
	Sales, _ := strconv.ParseFloat(strings.TrimSpace(fields[9]), 64)

	return client.Client{
		ClientId:     uuid,
		AssetCurrent: AssetCurrent,
		LiabCurrent:  LiabCurrent,
		AssetTotal:   AssetTotal,
		UtilCum:      UtilCum,
		EBITDA:       EBITDA,
		MarketPrice:  MarketPrice,
		SharesOut:    SharesOut,
		LiabTotal:    LiabTotal,
		Sales:        Sales,
	}
}
