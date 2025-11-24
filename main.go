package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// BrasilAPIResponse representa a resposta da BrasilAPI
type BrasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

// ViaCEPResponse representa a resposta do ViaCEP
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

// Result representa o resultado de uma requisição
type Result struct {
	API     string
	Address string
}

func main() {
	cep := "01153000"

	// Canal para receber o resultado
	resultChan := make(chan Result, 2)

	// Canal para timeout
	timeout := time.After(1 * time.Second)

	// Goroutine para BrasilAPI
	go func() {
		url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
		resp, err := http.Get(url)
		if err != nil {
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return
		}

		var data BrasilAPIResponse
		if err := json.Unmarshal(body, &data); err != nil {
			return
		}

		address := fmt.Sprintf("CEP: %s\nRua: %s\nBairro: %s\nCidade: %s\nEstado: %s",
			data.Cep, data.Street, data.Neighborhood, data.City, data.State)

		resultChan <- Result{
			API:     "BrasilAPI",
			Address: address,
		}
	}()

	// Goroutine para ViaCEP
	go func() {
		url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
		resp, err := http.Get(url)
		if err != nil {
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return
		}

		var data ViaCEPResponse
		if err := json.Unmarshal(body, &data); err != nil {
			return
		}

		address := fmt.Sprintf("CEP: %s\nRua: %s\nBairro: %s\nCidade: %s\nEstado: %s",
			data.Cep, data.Logradouro, data.Bairro, data.Localidade, data.Uf)

		resultChan <- Result{
			API:     "ViaCEP",
			Address: address,
		}
	}()

	// Select para pegar a primeira resposta ou timeout
	select {
	case result := <-resultChan:
		fmt.Printf("API mais rápida: %s\n\n", result.API)
		fmt.Println(result.Address)
	case <-timeout:
		fmt.Println("Erro: timeout de 1 segundo excedido")
	}
}
