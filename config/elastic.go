package config

import (
	"log"

	"github.com/elastic/go-elasticsearch/v8"
)

func InitElasticsearch() *elasticsearch.Client {
	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{
			"http://localhost:9200",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	return es
}
