package main

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
)

func cmdGet(domain string) {
	data := ReadFile(db_file)
	db := Parse(data)
	for _, d := range db.Domains {
		if d.Domain == domain {
			fmt.Printf("%s -> %s\n", d.Domain, d.Hash)
			os.Exit(0)
		}
	}
	fmt.Println(colorRed+"❌ not found:"+colorReset, domain)
	os.Exit(1)

}

func cmdAdd(domain string) {
	data := ReadFile(db_file)
	db := Parse(data)
	for _, d := range db.Domains {
		if d.Domain == domain {
			fmt.Println(colorYellow+"⚠️  already exists:"+colorReset, domain)
			os.Exit(1)
		}
	}
	var newFiled DomainName
	newFiled.Domain = domain
	newFiled.Hash = hashDomain(domain)
	db.Domains = append(db.Domains, newFiled)
	WriteFile(db_file, db)
	fmt.Println(colorGreen+"✅ added:"+colorReset, domain)

}

func cmdDelete(domain string) {
	var updatedDB DB
	var deletedItem DomainName
	data := ReadFile(db_file)
	db := Parse(data)
	for _, d := range db.Domains {
		if d.Domain != domain {
			updatedDB.Domains = append(updatedDB.Domains, d)
		} else {
			deletedItem = d // Сначала присваиваем!
		}
	}
	if deletedItem.Domain == "" {
		fmt.Println(colorRed + "❌ Не найден" + colorReset)
	} else {
		fmt.Println(colorGreen+"✅ Удален:", deletedItem.Domain)
		WriteFile(db_file, updatedDB)
	}
}

func cmdList() {
	var findedItem DB
	data := ReadFile(db_file)
	db := Parse(data)
	table := tablewriter.NewTable(os.Stdout)
	table.Header([]string{"DOMAIN", "HASH"})
	if len(os.Args) == 2 {
		if len(db.Domains) == 0 {
			fmt.Println(colorYellow + "⚠️  database is empty")
			return
		}

		for _, d := range db.Domains {
			table.Append([]string{d.Domain, d.Hash})
		}
		table.Render()

		fmt.Printf("\n%d domains\n", len(db.Domains))
	} else if len(os.Args) == 3 {
		sub_string := os.Args[2]
		if len(db.Domains) == 0 {
			fmt.Println(colorYellow + "⚠️  database is empty")
			return
		}
		for _, d := range db.Domains {
			length := len(sub_string)
			if len(d.Domain) < length {
				continue
			}
			if d.Domain[:length] == sub_string {
				findedItem.Domains = append(findedItem.Domains, d)
				table.Append([]string{d.Domain, d.Hash})
			}
		}
		if len(findedItem.Domains) == 0 {
			fmt.Println(colorRed+"❌ not found:"+colorReset, sub_string)
			return
		}
		table.Render()
		fmt.Printf("\n%d domains\n", len(findedItem.Domains))
	}
}
