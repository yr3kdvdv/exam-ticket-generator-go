package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yr3kdvdv/exam-ticket-generator-go/internal/lab2"
)

type sourceGroup struct {
	Name     string   `json:"name"`
	Students []string `json:"students"`
}

type sourceCatalog struct {
	Groups   []sourceGroup `json:"groups"`
	Problem  string        `json:"problem"`
	Warnings int           `json:"warnings"`
}

type issuedTicket struct {
	Number    string    `json:"number"`
	Group     string    `json:"group"`
	Student   string    `json:"student"`
	Questions [3]string `json:"questions"`
	Repeated  bool      `json:"repeated"`
}

type issuer struct {
	groups      lab2.Groups
	tickets     map[int]lab2.Ticket
	source      sourceCatalog
	resultsPath string
	mu          sync.Mutex
	pending     *lab2.Result
}

func newIssuer(base string) *issuer {
	groups, studentsErr := lab2.LoadStudents(filepath.Join(base, "students.xlsx"))
	tickets, warnings, ticketsErr := lab2.LoadTickets(filepath.Join(base, "tickets.docx"))

	source := sourceCatalog{
		Groups:   make([]sourceGroup, 0, len(groups.Names)),
		Warnings: len(warnings),
	}
	for _, name := range groups.Names {
		students := make([]string, 0, len(groups.Students[name]))
		for _, student := range groups.Students[name] {
			students = append(students, student.Label())
		}
		source.Groups = append(source.Groups, sourceGroup{Name: name, Students: students})
	}
	var problems []string
	for _, err := range []error{studentsErr, ticketsErr} {
		if err != nil {
			problems = append(problems, err.Error())
		}
	}
	source.Problem = strings.Join(problems, "\n")
	for _, warning := range warnings {
		log.Printf("tickets.docx: %s", warning)
	}

	return &issuer{
		groups:      groups,
		tickets:     tickets,
		source:      source,
		resultsPath: filepath.Join(base, "results.xlsx"),
	}
}

func (i *issuer) catalog() sourceCatalog {
	return i.source
}

func (i *issuer) issue(group string, index int) (issuedTicket, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.source.Problem != "" {
		return issuedTicket{}, fmt.Errorf("%s", i.source.Problem)
	}
	students := i.groups.Students[group]
	if index < 0 || index >= len(students) {
		return issuedTicket{}, fmt.Errorf("выберите группу и студента")
	}
	student := students[index]
	if i.pending == nil || i.pending.Group != group || i.pending.Student != student {
		result, err := lab2.PrepareResult(i.resultsPath, group, student, i.tickets, time.Now())
		if err != nil {
			return issuedTicket{}, err
		}
		i.pending = &result
	}
	result := *i.pending
	if err := lab2.SaveResult(i.resultsPath, result); err != nil {
		return issuedTicket{}, err
	}
	i.pending = nil
	return issuedTicket{
		Number:    fmt.Sprintf("%02d", result.TicketNumber),
		Group:     group,
		Student:   student.Label(),
		Questions: i.tickets[result.TicketNumber].Questions,
		Repeated:  result.Repeated,
	}, nil
}
