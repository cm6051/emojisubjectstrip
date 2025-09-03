package main

import (
	"bufio"
	"fmt"
	"mime"
	"os"
	"regexp"
	"strings"
	"unicode"
)

// StripEmojis removes all emoji characters from a string
func StripEmojis(text string) string {
	var result strings.Builder
	
	for _, r := range text {
		// Skip various emoji ranges
		switch {
		// Emoticons (1F600-1F64F)
		case r >= 0x1F600 && r <= 0x1F64F:
			continue
		// Miscellaneous Symbols and Pictographs (1F300-1F5FF)
		case r >= 0x1F300 && r <= 0x1F5FF:
			continue
		// Transport and Map Symbols (1F680-1F6FF)
		case r >= 0x1F680 && r <= 0x1F6FF:
			continue
		// Supplemental Symbols and Pictographs (1F900-1F9FF)
		case r >= 0x1F900 && r <= 0x1F9FF:
			continue
		// Symbols and Pictographs Extended-A (1FA70-1FAFF)
		case r >= 0x1FA70 && r <= 0x1FAFF:
			continue
		// Miscellaneous Symbols (2600-26FF)
		case r >= 0x2600 && r <= 0x26FF:
			continue
		// Dingbats (2700-27BF)
		case r >= 0x2700 && r <= 0x27BF:
			continue
		// Variation Selectors (FE00-FE0F)
		case r >= 0xFE00 && r <= 0xFE0F:
			continue
		// Other common emoji ranges
		case r >= 0x1F004 && r <= 0x1F0CF: // Mahjong, playing cards
			continue
		case r >= 0x1F170 && r <= 0x1F251: // Enclosed alphanumeric supplement
			continue
		// Regional indicators (flags)
		case r >= 0x1F1E0 && r <= 0x1F1FF:
			continue
		// Check if it's a symbol character
		case unicode.Is(unicode.So, r): // Other symbols
			continue
		default:
			result.WriteRune(r)
		}
	}
	
	return strings.TrimSpace(result.String())
}

// DecodeMimeHeader decodes MIME encoded-word format and strips emojis
func DecodeMimeHeader(encodedText string) string {
	// First decode any MIME encoding
	decoder := new(mime.WordDecoder)
	decoded, err := decoder.DecodeHeader(encodedText)
	if err != nil {
		// If decoding fails, try to strip emojis from original text
		return StripEmojis(encodedText)
	}
	
	// Strip emojis from decoded text
	return StripEmojis(decoded)
}

// ProcessSubjectLine processes a subject line (which may span multiple lines)
func ProcessSubjectLine(subjectValue string) string {
	// Clean up line breaks and extra whitespace in folded headers
	cleaned := regexp.MustCompile(`\r?\n[ \t]+`).ReplaceAllString(subjectValue, " ")
	cleaned = strings.TrimSpace(cleaned)
	
	// Decode MIME and strip emojis
	return DecodeMimeHeader(cleaned)
}

// IsHeaderContinuation checks if a line is a continuation of the previous header
func IsHeaderContinuation(line string) bool {
	// RFC822: continuation lines start with whitespace (space or tab)
	return len(line) > 0 && (line[0] == ' ' || line[0] == '\t')
}

// IsSubjectHeader checks if a line starts a Subject header
func IsSubjectHeader(line string) bool {
	// Case-insensitive check for "Subject:" at the start of the line
	lower := strings.ToLower(strings.TrimSpace(line))
	return strings.HasPrefix(lower, "subject:")
}

// ExtractSubjectValue extracts the value part from a Subject header line
func ExtractSubjectValue(line string) string {
	// Find the colon and extract everything after it
	colonIndex := strings.Index(line, ":")
	if colonIndex == -1 {
		return ""
	}
	
	value := line[colonIndex+1:]
	return strings.TrimSpace(value)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	inHeaders := true
	inSubject := false
	var subjectLines []string
	
	for scanner.Scan() {
		line := scanner.Text()
		
		// Check if we've reached the end of headers
		if inHeaders && strings.TrimSpace(line) == "" {
			// Process accumulated subject lines before outputting
			if len(subjectLines) > 0 {
				// Extract the header name and process the value
				firstLine := subjectLines[0]
				colonIndex := strings.Index(firstLine, ":")
				if colonIndex != -1 {
					headerName := firstLine[:colonIndex+1]
					headerValue := firstLine[colonIndex+1:]
					
					// Add continuation lines
					for i := 1; i < len(subjectLines); i++ {
						headerValue += "\n" + subjectLines[i]
					}
					
					// Process the complete subject value
					processedValue := ProcessSubjectLine(headerValue)
					
					// Output the processed subject line
					fmt.Printf("%s %s\n", headerName, processedValue)
				}
				
				subjectLines = nil
				inSubject = false
			}
			
			inHeaders = false
			fmt.Println(line) // Output the blank line that separates headers from body
			continue
		}
		
		if inHeaders {
			if inSubject {
				// Check if this line continues the subject header
				if IsHeaderContinuation(line) {
					subjectLines = append(subjectLines, line)
					continue
				} else {
					// This is a new header, so process the accumulated subject first
					if len(subjectLines) > 0 {
						// Combine all subject lines
						firstLine := subjectLines[0]
						colonIndex := strings.Index(firstLine, ":")
						if colonIndex != -1 {
							headerName := firstLine[:colonIndex+1]
							headerValue := firstLine[colonIndex+1:]
							
							// Add continuation lines
							for i := 1; i < len(subjectLines); i++ {
								headerValue += "\n" + subjectLines[i]
							}
							
							// Process the complete subject value
							processedValue := ProcessSubjectLine(headerValue)
							
							// Output the processed subject line
							fmt.Printf("%s %s\n", headerName, processedValue)
						}
						
						subjectLines = nil
					}
					inSubject = false
				}
			}
			
			if IsSubjectHeader(line) {
				// Start collecting subject lines
				inSubject = true
				subjectLines = []string{line}
				continue
			}
		}
		
		// For all other lines (non-subject headers and body), output as-is
		if !inSubject {
			fmt.Println(line)
		}
	}
	
	// Handle case where subject is the last header (no blank line after)
	if len(subjectLines) > 0 {
		firstLine := subjectLines[0]
		colonIndex := strings.Index(firstLine, ":")
		if colonIndex != -1 {
			headerName := firstLine[:colonIndex+1]
			headerValue := firstLine[colonIndex+1:]
			
			// Add continuation lines
			for i := 1; i < len(subjectLines); i++ {
				headerValue += "\n" + subjectLines[i]
			}
			
			// Process the complete subject value
			processedValue := ProcessSubjectLine(headerValue)
			
			// Output the processed subject line
			fmt.Printf("%s %s\n", headerName, processedValue)
		}
	}
	
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading from stdin: %v\n", err)
		os.Exit(1)
	}
}
