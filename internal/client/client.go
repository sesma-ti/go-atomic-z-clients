package client

import (
	"fmt"
	"os"
	"strconv"
)

type Client struct {
	ClientId     string
	AssetCurrent float64
	LiabCurrent  float64
	AssetTotal   float64
	UtilCum      float64
	EBITDA       float64
	MarketPrice  float64
	SharesOut    float64
	LiabTotal    float64
	Sales        float64
}

func NewClient() *Client {
	return &Client{}
}

func (c Client) A() float64 {
	return (c.AssetCurrent - c.LiabCurrent) / c.AssetTotal
}

func (c Client) B() float64 {
	return c.UtilCum / c.AssetTotal
}

func (c Client) C() float64 {
	return c.EBITDA / c.AssetTotal
}

func (c Client) D() float64 {
	marketCap := c.MarketPrice * c.SharesOut

	return marketCap / c.LiabTotal
}

func (c Client) E() float64 {
	return c.Sales / c.AssetTotal
}

func (c Client) Z() (float64, int8) {
	aCoef, _ := strconv.ParseFloat(os.Getenv("A_COEF"), 64)
	bCoef, _ := strconv.ParseFloat(os.Getenv("B_COEF"), 64)
	cCoef, _ := strconv.ParseFloat(os.Getenv("C_COEF"), 64)
	dCoef, _ := strconv.ParseFloat(os.Getenv("D_COEF"), 64)
	eCoef, _ := strconv.ParseFloat(os.Getenv("E_COEF"), 64)

	statusUpperCoef, _ := strconv.ParseFloat(os.Getenv("UPPER_COEF"), 64)
	statusLowerCoef, _ := strconv.ParseFloat(os.Getenv("LOWER_COEF"), 64)

	z := (c.A() * aCoef) +
		(c.B() * bCoef) +
		(c.C() * cCoef) +
		(c.D() * dCoef) +
		(c.E() * eCoef)

	var status int8 = 0

	if z > statusUpperCoef {
		status = 1
	} else if z <= statusUpperCoef && z > statusLowerCoef {
		status = 0
	} else if z <= statusLowerCoef {
		status = -1
	}

	return z, status
}

func (c Client) String() string {
	z, _ := c.Z()
	return fmt.Sprintf(
		"ClientId: %s | AssetCurrent: %.2f | LiabCurrent: %.2f | AssetTotal: %.2f | UtilCum: %.2f | EBITDA: %.2f | MarketPrice: %.2f | SharesOut: %.2f | LiabTotal: %.2f | Sales: %.2f\nValoracion Z: %.2f",
		c.ClientId, c.AssetCurrent, c.LiabCurrent, c.AssetTotal, c.UtilCum, c.EBITDA, c.MarketPrice, c.SharesOut, c.LiabTotal, c.Sales, z,
	)
}
