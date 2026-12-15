// Package roxyapi is the Astrology API SDK for Go: natal charts, horoscopes, Vedic
// kundli, tarot, numerology, human design and 18+ insight domains on one key, 261+
// endpoints, planet positions verified against NASA JPL Horizons.
//
// # Install
//
//	go get github.com/RoxyAPI/sdk-go
//
// # Quickstart
//
//	package main
//
//	import (
//		"context"
//		"fmt"
//		"os"
//
//		roxyapi "github.com/RoxyAPI/sdk-go"
//	)
//
//	func main() {
//		roxy, err := roxyapi.NewRoxy(os.Getenv("ROXY_API_KEY"))
//		if err != nil {
//			panic(err)
//		}
//		resp, err := roxy.Astrology.ListZodiacSigns(context.Background(), nil)
//		if err != nil {
//			panic(err) // a 4xx or 5xx arrives here as *roxyapi.RoxyError
//		}
//		fmt.Println(resp.JSON200)
//	}
//
// # Shape
//
// Methods are grouped by domain on the [Roxy] value returned by [NewRoxy]
// (roxy.Astrology, roxy.VedicAstrology, roxy.Numerology and so on). Each method
// returns the typed response whose JSON200 field holds the parsed body on success;
// any 4xx or 5xx is returned as a [RoxyError] you can switch on by Code. The
// underlying generated ClientWithResponses stays exported for advanced use.
//
// The full method reference lives in docs/llms-full.txt and at https://roxyapi.com/docs/sdk.
package roxyapi
