// Package main
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type currencies map[string]float64

type DateOnly struct {
	time.Time
}

const layoutDateOnly = "2006-01-02"

func (d *DateOnly) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	t, err := time.Parse(layoutDateOnly, s)
	if err != nil {
		return err
	}

	d.Time = t

	return nil
}

type Table struct {
	Base  string     `json:"base"`
	Date  DateOnly   `json:"date"`
	Rates currencies `json:"rates"`
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("numero de argumentos invalido")
		os.Exit(1)
	}

	value, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Println("valor invalido")
		os.Exit(1)
	}

	data, err := os.ReadFile("currency.json")
	if err != nil {
		fmt.Println("Arquivo invalido")
		os.Exit(1)
	}

	var table Table

	if err = json.Unmarshal(data, &table); err != nil {
		fmt.Println("A leitura do json falhou")
		os.Exit(1)
	}

	currency := strings.ToUpper(os.Args[2])
	tax, ok := table.Rates[currency]

	if !ok {
		fmt.Println("moeda invalida")
		os.Exit(1)
	}

	s := fmt.Sprintf("%.2f", value*tax)
	s = strings.ReplaceAll(s, ".", ",")
	fmt.Printf("%s \n", s)
}
