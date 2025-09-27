package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type ViaCEPResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

type BrasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
}

type Address struct {
	API          string
	CEP          string
	Street       string
	Neighborhood string
	City         string
	State        string
}

func fetchViaCEP(cep string, ch chan<- Address) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var data ViaCEPResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return
	}

	ch <- Address{
		API:          "ViaCEP",
		CEP:          data.Cep,
		Street:       data.Logradouro,
		Neighborhood: data.Bairro,
		City:         data.Localidade,
		State:        data.Uf,
	}
}

func fetchBrasilAPI(cep string, ch chan<- Address) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var data BrasilAPIResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return
	}

	ch <- Address{
		API:          "BrasilAPI",
		CEP:          data.Cep,
		Street:       data.Street,
		Neighborhood: data.Neighborhood,
		City:         data.City,
		State:        data.State,
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <cep>")
		return
	}
	cep := os.Args[1]

	addressChan := make(chan Address)

	go fetchViaCEP(cep, addressChan)
	go fetchBrasilAPI(cep, addressChan)

	select {
	case result := <-addressChan:
		fmt.Printf("API Winner: %s\n", result.API)
		fmt.Printf("CEP: %s\n", result.CEP)
		fmt.Printf("Street: %s\n", result.Street)
		fmt.Printf("Neighborhood: %s\n", result.Neighborhood)
		fmt.Printf("City: %s\n", result.City)
		fmt.Printf("State: %s\n", result.State)

	case <-time.After(1 * time.Second):
		fmt.Println("Error: Request timeout")
	}
}
