package script_test

import (
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/bitfield/script"
)

func TestDirnameReturnsExpectedResultsOnPlatformsWithBackslashPathSeparator(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		path string
		want string
	}{
		{`C:\`, "C:\\\n"},
		{`C:\a\b`, "C:\\a\n"},
		{`C:a\b`, "C:a\n"},
		{`\\host\share`, "\\\\host\\share\n"},
		{`\\host\share\a\b`, "\\\\host\\share\\a\n"},
		{`C:\Program Files\PHP\a`, "C:\\Program Files\\PHP\n"},
	}
	for _, tc := range testCases {
		got, err := script.Echo(tc.path).Dirname().String()
		if err != nil {
			t.Fatal(err)
		}
		if tc.want != got {
			t.Errorf("%q: want %q, got %q", tc.path, tc.want, got)
		}
	}
}

func ExampleFindFiles() {
	script.FindFiles("testdata/multiple_files_with_subdirectory").Stdout()
	// Output:
	// testdata\multiple_files_with_subdirectory\1.txt
	// testdata\multiple_files_with_subdirectory\2.txt
	// testdata\multiple_files_with_subdirectory\3.tar.zip
	// testdata\multiple_files_with_subdirectory\dir\.hidden
	// testdata\multiple_files_with_subdirectory\dir\1.txt
	// testdata\multiple_files_with_subdirectory\dir\2.txt
}

func ExampleListFiles() {
	script.ListFiles("testdata/multiple_files_with_subdirectory").Stdout()
	// Output:
	// testdata\multiple_files_with_subdirectory\1.txt
	// testdata\multiple_files_with_subdirectory\2.txt
	// testdata\multiple_files_with_subdirectory\3.tar.zip
	// testdata\multiple_files_with_subdirectory\dir
}

func ExamplePipe_Basename() {
	input := []string{
		"",
		"/",
		"/root",
		"/tmp/example.php",
		"/var/tmp/",
		"./src/filters",
		"C:\\Program Files",
	}
	script.Slice(input).Basename().Stdout()
	// Output:
	// .
	// \
	// root
	// example.php
	// tmp
	// filters
	// Program Files
}

func ExamplePipe_Dirname() {
	input := []string{
		"",
		"/",
		"/root",
		"/tmp/example.php",
		"/var/tmp/",
		"./src/filters",
		"C:/Program Files",
	}
	script.Slice(input).Dirname().Stdout()
	// Output:
	// .
	// \
	// \
	// \tmp
	// \var
	// ./src
	// C:\
}

func Example_listExecutables() {
	// Counts and prints executable files in a given directory. On Windows,
	// a file is executable if its extension is listed in %PATHEXT%
	// (such as .exe, .bat or .cmd).
	//
	// Equivalent PowerShell command:
	//
	//	Get-ChildItem testdata\executables -File | Where-Object { ($env:PATHEXT -split ';') -contains $_.Extension.ToUpper() }

	paths, err := script.ListFiles("testdata/executables").Slice()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
	}

	var numExecutables int
	for _, path := range paths {
		if _, err := exec.LookPath(path); err == nil {
			fmt.Println(path)
			numExecutables++
		} else {
			fmt.Fprintln(os.Stderr, err.Error())
		}
	}
	fmt.Println(numExecutables)
	// Output:
	// testdata\executables\hello.bat
	// 1
}

func TestShell_ExpandsEnvironmentVariablesSetViaWithEnvOnWindows(t *testing.T) {
	t.Parallel()
	env := []string{"ENV1=test1"}
	got, err := script.NewPipe().WithEnv(env).Shell("echo ENV1=%ENV1%").String()
	if err != nil {
		t.Fatal(err)
	}
	want := "ENV1=test1\r\n"
	if want != got {
		t.Errorf("want %q, got %q", want, got)
	}
}
