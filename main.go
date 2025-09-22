package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/atotto/clipboard"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: youtube-clipper <startTime> <endTime>")
		fmt.Println("Time format examples: 1:30, 2:15:30, 90 (seconds)")
		os.Exit(1)
	}

	startTime := os.Args[1]
	endTime := os.Args[2]

	startSeconds, err := parseTimeToSeconds(startTime)
	if err != nil {
		fmt.Printf("Error parsing start time '%s': %v\n", startTime, err)
		os.Exit(1)
	}

	endSeconds, err := parseTimeToSeconds(endTime)
	if err != nil {
		fmt.Printf("Error parsing end time '%s': %v\n", endTime, err)
		os.Exit(1)
	}

	if endSeconds <= startSeconds {
		fmt.Println("Error: End time must be greater than start time")
		os.Exit(1)
	}

	// Generate the iframe HTML
	iframe := fmt.Sprintf(`<iframe src="https://www.youtube.com/embed/#?start=%d&end=%d" height="480" width="95%%" seamless="seamless" frameborder="0" allowfullscreen></iframe>`, 
		startSeconds, endSeconds)

	// Copy to clipboard
	err = clipboard.WriteAll(iframe)
	if err != nil {
		fmt.Printf("Error copying to clipboard: %v\n", err)
		fmt.Println("Generated iframe:")
		fmt.Println(iframe)
		os.Exit(1)
	}

	fmt.Printf("Successfully copied iframe to clipboard!\n")
	fmt.Printf("Start time: %s (%d seconds)\n", startTime, startSeconds)
	fmt.Printf("End time: %s (%d seconds)\n", endTime, endSeconds)
	fmt.Printf("Generated iframe:\n%s\n", iframe)
}

// parseTimeToSeconds converts time string to seconds
// Supports formats: "90" (seconds), "1:30" (mm:ss), "2:15:30" (hh:mm:ss)
func parseTimeToSeconds(timeStr string) (int, error) {
	timeStr = strings.TrimSpace(timeStr)
	
	// Check if it's already in seconds (just a number)
	if seconds, err := strconv.Atoi(timeStr); err == nil {
		if seconds < 0 {
			return 0, fmt.Errorf("time cannot be negative")
		}
		return seconds, nil
	}

	// Split by colons
	parts := strings.Split(timeStr, ":")
	
	var totalSeconds int
	
	switch len(parts) {
	case 2: // mm:ss format
		minutes, err := strconv.Atoi(parts[0])
		if err != nil || minutes < 0 {
			return 0, fmt.Errorf("invalid minutes: %s", parts[0])
		}
		
		seconds, err := strconv.Atoi(parts[1])
		if err != nil || seconds < 0 || seconds >= 60 {
			return 0, fmt.Errorf("invalid seconds: %s (must be 0-59)", parts[1])
		}
		
		totalSeconds = minutes*60 + seconds
		
	case 3: // hh:mm:ss format
		hours, err := strconv.Atoi(parts[0])
		if err != nil || hours < 0 {
			return 0, fmt.Errorf("invalid hours: %s", parts[0])
		}
		
		minutes, err := strconv.Atoi(parts[1])
		if err != nil || minutes < 0 || minutes >= 60 {
			return 0, fmt.Errorf("invalid minutes: %s (must be 0-59)", parts[1])
		}
		
		seconds, err := strconv.Atoi(parts[2])
		if err != nil || seconds < 0 || seconds >= 60 {
			return 0, fmt.Errorf("invalid seconds: %s (must be 0-59)", parts[2])
		}
		
		totalSeconds = hours*3600 + minutes*60 + seconds
		
	default:
		return 0, fmt.Errorf("invalid time format: %s (use formats like '90', '1:30', or '2:15:30')", timeStr)
	}
	
	return totalSeconds, nil
}
