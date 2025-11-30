package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"

	"github.com/gocolly/colly"
)

type Stock struct {
	company, price, change string
}

func main() {
	tickers := []string{
		"AAPL",  // Apple
		"MSFT",  // Microsoft
		"GOOGL", // Alphabet (Google)
		"AMZN",  // Amazon
		"META",  // Meta (Facebook)
		"NVDA",  // NVIDIA
		"TSLA",  // Tesla (tech/EV/AI)
		"AMD",   // Advanced Micro Devices
		"INTC",  // Intel
		"IBM",   // IBM
		"ADBE",  // Adobe
		"CRM",   // Salesforce
		"ORCL",  // Oracle
		"CSCO",  // Cisco
		"QCOM",  // Qualcomm (chips)
		"ASML",  // ASML (litografía avanzada)
		"ARM",   // ARM Holdings
		"SHOP",  // Shopify
		"SQ",    // Block (CashApp)
		"NET",   // Cloudflare (infraestructura web)
		"SMCI",  // Super Micro Computer (servidores IA)
		"PLTR",  // Palantir (big data)
		"SNOW",  // Snowflake (data cloud)
		"ROKU",  // Roku (streaming tech)
		"SPCE",  // Virgin Galactic (space tech)
	}

	stocks := []Stock{}

	c := colly.NewCollector()
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Consulting:", r.URL)
	})
	c.OnError(func(_ *colly.Response, err error) {
		log.Println("Error: ", err)
	})

	c.OnHTML("div#quote-header-info", func(e *colly.HTMLElement) {
		stock := Stock{}

		stock.company = e.ChildText("h1")
		fmt.Println("Company: ", stock.company)
		stock.price = e.ChildText("fin-streamer[data-field='regularMarketPrice']")
		fmt.Println("Price:", stock.price)
		stock.change = e.ChildText("fin-streamer[data-field='regularMarketChangePercent']")
		fmt.Println("Change:", stock.change)

		stocks = append(stocks, stock)
	})

	c.Wait()

	for _, t := range tickers {
		c.Visit("http://finance.yahoo.com/quote/" + t + "/")
	}

	fmt.Println(stocks)

	file, err := os.Create("stocks.csv")
	if err != nil {
		log.Fatalln("Failed to create output CSV file", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	headers := []string{
		"company",
		"price",
		"change",
	}

	writer.Write(headers)

	for _, stock := range stocks {
		record := []string{
			stock.company,
			stock.price,
			stock.change,
		}
		writer.Write(record)
	}

}
