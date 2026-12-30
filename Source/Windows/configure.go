package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func readCatalogueFile(path string) ([]byte, bool, error) {
	st, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !st.Mode().IsRegular() || st.Size() > 32768 {
		return nil, false, fmt.Errorf("apps.json is not a regular catalogue file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 32769))
	if err != nil || len(b) > 32768 {
		return nil, false, fmt.Errorf("cannot read catalogue")
	}
	return b, true, nil
}
func encodeCatalogue(list []appDefinition) ([]byte, error) {
	if list == nil {
		list = []appDefinition{}
	}
	b, err := json.MarshalIndent(struct {
		Apps []appDefinition `json:"apps"`
	}{list}, "", "  ")
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	if _, err = parseAppCatalog(bytes.NewReader(b)); err != nil {
		return nil, err
	}
	return b, nil
}
func saveCatalogue(path string, original []byte, existed bool, list []appDefinition) error {
	data, err := encodeCatalogue(list)
	if err != nil {
		return err
	}
	current, exists, err := readCatalogueFile(path)
	if err != nil || exists != existed || !bytes.Equal(current, original) {
		return fmt.Errorf("apps.json changed; reopen the wizard")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".apps-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func configureApps(in io.Reader, out io.Writer, path string, exists func(string) bool) error {
	original, existed, err := readCatalogueFile(path)
	if err != nil {
		return err
	}
	list := []appDefinition{}
	if existed {
		list, err = parseAppCatalog(bytes.NewReader(original))
		if err != nil {
			return fmt.Errorf("Invalid apps.json; existing file preserved: %w", err)
		}
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 1024), 4096)
	ask := func(prompt string) (string, bool) {
		fmt.Fprint(out, prompt)
		if !scanner.Scan() {
			return "", false
		}
		return strings.TrimSpace(scanner.Text()), true
	}
	fmt.Fprintln(out, "PC CONTROL 2.2 | Local app catalogue (network is not started)")
	for {
		fmt.Fprintln(out, "\nApproved programs:")
		for i, a := range list {
			fmt.Fprintf(out, "%d. %s — %s\n", i+1, a.Label, a.Exe)
		}
		if len(list) == 0 {
			fmt.Fprintln(out, "(empty)")
		}
		choice, ok := ask("1 Add | 2 Remove | 3 Save and exit | 0 Cancel: ")
		if !ok {
			return scanner.Err()
		}
		switch choice {
		case "0":
			return nil
		case "1":
			if len(list) >= 20 {
				fmt.Fprintln(out, "Maximum 20 programs.")
				continue
			}
			label, ok := ask("Display name: ")
			if !ok {
				return scanner.Err()
			}
			exe, ok := ask("Full .exe path (paste or drag file here): ")
			if !ok {
				return scanner.Err()
			}
			if len(exe) >= 2 && exe[0] == '"' && exe[len(exe)-1] == '"' {
				exe = exe[1 : len(exe)-1]
			}
			if !validAppPath(exe) || !exists(exe) {
				fmt.Fprintln(out, "Invalid, restricted or missing .exe.")
				continue
			}
			seen := map[string]bool{}
			duplicate := false
			for _, a := range list {
				seen[a.ID] = true
				if strings.EqualFold(a.Exe, exe) {
					duplicate = true
				}
			}
			if duplicate {
				fmt.Fprintln(out, "Already approved.")
				continue
			}
			id := ""
			for i := 1; i <= 21; i++ {
				candidate := fmt.Sprintf("app_%d", i)
				if !seen[candidate] {
					id = candidate
					break
				}
			}
			next := append(append([]appDefinition{}, list...), appDefinition{ID: id, Label: label, Exe: exe})
			if _, err := encodeCatalogue(next); err != nil {
				fmt.Fprintln(out, "Invalid display name or path.")
				continue
			}
			list = next
		case "2":
			s, ok := ask("Program number to remove: ")
			if !ok {
				return scanner.Err()
			}
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > len(list) {
				fmt.Fprintln(out, "Invalid number.")
				continue
			}
			list = append(list[:n-1], list[n:]...)
		case "3":
			confirm, ok := ask("Save these approved programs to apps.json? [y/N]: ")
			if !ok {
				return scanner.Err()
			}
			if strings.ToLower(confirm) != "y" {
				continue
			}
			if err := saveCatalogue(path, original, existed, list); err != nil {
				return err
			}
			fmt.Fprintln(out, "Saved. Start PC CONTROL normally to use the catalogue.")
			return nil
		default:
			fmt.Fprintln(out, "Choose 0, 1, 2 or 3.")
		}
	}
}
func localConfigure() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return configureApps(os.Stdin, os.Stdout, filepath.Join(filepath.Dir(exe), "apps.json"), func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && info.Mode().IsRegular()
	})
}
