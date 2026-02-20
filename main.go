package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/generative-ai-go/genai"
	"github.com/joho/godotenv"

	//"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

func main() {
	ctx := context.Background()

	//Cargar la api key de .env
	error := godotenv.Load()
	if error != nil {
		log.Fatal("Error al cargar .env")
	}
	//Cargamos la linea API KEY
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("variable API KEY es null")
	}
	

	client, err := genai.NewClient(ctx,option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatalf("Error al crear el cliente: %v", err)
	}

	//Esta parte es para listar las versiones que tenemos disponibles con nuestra version

	/*fmt.Println("Buscando modelos disponibles...")
	iter := client.ListModels(ctx)
	for {
		m, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("- ", m.Name)
	}*/

	//Seleccionamos el modelo que queremos usar
	model := client.GenerativeModel("models/gemini-3-flash-preview")
	//Escribimos el mensaje que queremos enviar al modelo y mostramos la respuesta
	for true{
		reader:= bufio.NewReader(os.Stdin)
		fmt.Println("Escribe algo: ")
		input, _ := reader.ReadString('\n')
		fmt.Println("Analizando la consulta")

		resp, err := model.GenerateContent(ctx, genai.Text(input))
		if err != nil {
			log.Fatal(err)
		}
	
		for _, cand := range resp.Candidates {
			if cand.Content != nil {
				for _, part := range cand.Content.Parts {
					fmt.Print(part)
				}
			}
		}//fin preguntar 
	}
}