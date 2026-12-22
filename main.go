package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var scanner = bufio.NewScanner(os.Stdin)

type Contact struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

//var contacts = []Contact{
//	{Name: "Ada Lovelace", Phone: "444-1212", Email: "ada@lovelace.com"},
//	{Name: "Grace Hopper", Phone: "555-1212", Email: "grace@hopper.com"},
//	{Name: "Alan Turing", Phone: "454-1212", Email: "alan@turing.com"},
//}

const contactsFile = "contacts.json"

var contacts []Contact

func prompt(label string) string {
	fmt.Print(label)
	scanner.Scan()
	return scanner.Text()
}

func listContacts() {
	if len(contacts) == 0 {
		fmt.Println("No contacts found")
		return
	}
	for i, contact := range contacts {
		fmt.Printf("%d. %s\n", i+1, contact.Name)
	}
}

func printContact(number int, contact Contact) {
	fmt.Printf("%d. %s (%s, %s)\n", number, contact.Name, contact.Phone, contact.Email)
}

func addContact() {
	name := strings.TrimSpace(prompt("Name: "))
	if name == "" {
		fmt.Println("Name cannot be empty")
		return
	}
	phone := strings.TrimSpace(prompt("Phone: "))
	email := strings.TrimSpace(prompt("Email: "))
	contacts = append(contacts, Contact{Name: name, Phone: phone, Email: email})
	saveContacts()
	fmt.Printf("Added new contact: %s.\n", name)
}

func pickContact() int {
	listContacts()
	input := prompt("Contact number: ")
	number, err := strconv.Atoi(input)
	if err != nil || number < 1 || number > len(contacts) {
		fmt.Println("No contact with that number")
		return -1
	}
	return number - 1

}

func editContact() {
	index := pickContact()
	if index == -1 {
		return
	}
	if name := prompt(fmt.Sprintf("Name [%s]: ", contacts[index].Name)); name != "" {
		contacts[index].Name = name
	}
	if phone := prompt(fmt.Sprintf("Phone [%s]: ", contacts[index].Phone)); phone != "" {
		contacts[index].Phone = phone
	}
	if email := prompt(fmt.Sprintf("Email [%s]: ", contacts[index].Email)); email != "" {
		contacts[index].Email = email
	}
	saveContacts()
	fmt.Printf("Updated %s.\n", contacts[index].Name)
}

func deleteContact() {
	index := pickContact()
	if index == -1 {
		return
	}
	removed := contacts[index]
	contacts = append(contacts[:index], contacts[index+1:]...)
	saveContacts()
	fmt.Printf("Deleted %s.\n", removed.Name)
}

func viewContact() {
	index := pickContact()
	if index == -1 {
		return
	}
	contact := contacts[index]
	printContact(index, contact)
}

func searchContacts() {
	term := strings.ToLower(prompt("Search for: "))
	var matches []Contact

	for _, contact := range contacts {
		if strings.Contains(strings.ToLower(contact.Name), term) {
			matches = append(matches, contact)
		}
	}
	if len(matches) == 0 {
		fmt.Println("No contacts found")
		return
	}
	for i, contact := range matches {
		printContact(i+1, contact)
	}
}

func loadContacts() []Contact {

	data, err := os.ReadFile(contactsFile)
	if err != nil {
		return []Contact{}
	}
	var loaded []Contact
	err = json.Unmarshal(data, &loaded)
	if err != nil {
		fmt.Println("There was a problem loading the contacts.")
		return []Contact{}
	}
	return loaded

}

func saveContacts() {
	data, err := json.MarshalIndent(contacts, "", " ")
	err = os.WriteFile(contactsFile, data, 0644)
	if err != nil {
		fmt.Println("There was a problem saving the file.")
	}
}

func main() {
	contacts = loadContacts()

	for {
		fmt.Println()
		fmt.Println("=== Address Book ===")
		fmt.Println("1. List Contacts")
		fmt.Println("2. Add Contact")
		fmt.Println("3. Search Contacts")
		fmt.Println("4. Edit Contact")
		fmt.Println("5. Delete Contact")
		fmt.Println("6. View Contact")
		fmt.Println("7. Quit")
		choice := prompt("Choose an option: ")

		switch choice {
		case "1":
			listContacts()
		case "2":
			addContact()
		case "3":
			searchContacts()
		case "4":
			editContact()
		case "5":
			deleteContact()
		case "6":
			viewContact()
		case "7":
			fmt.Println("Goodbye")
			return
		default:
			fmt.Println("Please choose a number from the menu.")

		}
	}

}
