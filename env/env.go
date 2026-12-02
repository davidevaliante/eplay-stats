package env

import (
	"fmt"
	"os"
)

type EnvContainer struct {
	ServiceBusSignature string
	ApiToken            string
	PartnerId           string
	Port                string
}

var Env *EnvContainer

func Read() error {
	// Get environment variables
	serviceBusSignature := os.Getenv("SERVICE_BUS_SIGNATURE")
	apiToken := os.Getenv("API_TOKEN")
	partnerID := os.Getenv("PARTNER_ID")
	port := os.Getenv("PORT")

	if serviceBusSignature == "" || apiToken == "" {
		return fmt.Errorf("SERVICE_BUS_SIGNATURE and API_TOKEN must be set")
	}

	env := &EnvContainer{
		ServiceBusSignature: serviceBusSignature,
		ApiToken:            apiToken,
		PartnerId:           partnerID,
		Port:                port,
	}

	Env = env

	return nil
}
