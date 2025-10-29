package main

import (
	"archive/zip"
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// N is the number of C files to scan for (q1.c to qN.c)
const N = 5

func main() {
	fmt.Printf("Scanning for q1.c to q%d.c...\n", N)

	missingFiles := []string{}
	foundFiles := []string{}

	for i := 1; i <= N; i++ {
		filename := fmt.Sprintf("q%d.c", i)
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			missingFiles = append(missingFiles, filename)
		} else {
			foundFiles = append(foundFiles, filename)
		}
	}

	if len(missingFiles) > 0 {
		fmt.Fprintf(os.Stderr, "Error: The following files are missing:\n")
		for _, file := range missingFiles {
			fmt.Fprintf(os.Stderr, "  - %s\n", file)
		}
		os.Exit(1)
	}

	fmt.Printf("All %d files found!\n", N)

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your student ID: ")
	studentID, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading student ID: %v\n", err)
		os.Exit(1)
	}

	studentID = strings.TrimSpace(studentID)

	if studentID == "" {
		fmt.Fprintf(os.Stderr, "Error: Student ID cannot be empty\n")
		os.Exit(1)
	}

	zipFilename := fmt.Sprintf("%s.zip", studentID)

	if err := createZipArchive(zipFilename, foundFiles); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating zip archive: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully created %s with %d files\n", zipFilename, len(foundFiles))
	fmt.Printf("Please submit the zip file by uploading into Examena.\n")
}

func createZipArchive(zipFilename string, files []string) error {
	zipFile, err := os.Create(zipFilename)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %w", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	for _, filename := range files {
		if err := addFileToZip(zipWriter, filename); err != nil {
			return fmt.Errorf("failed to add %s to zip: %w", filename, err)
		}
	}

	return nil
}

func addFileToZip(zipWriter *zip.Writer, filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	header, err := zip.FileInfoHeader(fileInfo)
	if err != nil {
		return fmt.Errorf("failed to create zip header: %w", err)
	}

	header.Name = filepath.Base(filename)
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("failed to create writer in zip: %w", err)
	}

	if _, err := io.Copy(writer, file); err != nil {
		return fmt.Errorf("failed to write file to zip: %w", err)
	}

	return nil
}
