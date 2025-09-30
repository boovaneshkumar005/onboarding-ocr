package api

import (
	"regexp"
	"strings"
)

func extractAadhaar(text string) string {
	re := regexp.MustCompile(`\b\d{4}\s?\d{4}\s?\d{4}\b`)
	match := re.FindString(text)
	return strings.ReplaceAll(match, " ", "")
}

func extractPAN(text string) string {
	re := regexp.MustCompile(`\b[A-Z]{5}[0-9]{4}[A-Z]\b`)
	return re.FindString(text)
}

func extractBankAccount(text string) string {
	re := regexp.MustCompile(`\b\d{9,18}\b`)
	return re.FindString(text)
}

func extractIFSC(text string) string {
	re := regexp.MustCompile(`\b[A-Z]{4}0[A-Z0-9]{6}\b`)
	return re.FindString(text)
}
