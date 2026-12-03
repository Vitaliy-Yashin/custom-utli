package main

type DomainName struct {
	Domain string `json:"domain"`
	Hash   string `json:"hash"`
}
type DB struct {
	Domains []DomainName `json:"domains"`
}
