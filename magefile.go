//go:build mage

package main

import (
	"fmt"
	"os"

	"github.com/magefile/mage/sh"
)

// BinaryName is the name of the compiled binary.
var BinaryName = "dns"

// DockerRegistry is the Docker Hub namespace images are pushed to.
var DockerRegistry = "mxssl"

// Build the app
func Build() error {
	if err := sh.RunWith(map[string]string{"CGO_ENABLED": "0"}, "go", "build", "-v", "-trimpath", "-o", BinaryName); err != nil {
		return err
	}
	fmt.Printf("%s is successfully built\n", BinaryName)
	return nil
}

// Lint the app
func Lint() error {
	return sh.RunV("golangci-lint", "run")
}

// Clean delete compiled binary
func Clean() error {
	if !fileExists(BinaryName) {
		return fmt.Errorf("cannot delete binary: %s doesn't exist", BinaryName)
	}
	if err := sh.Run("rm", "-f", BinaryName); err != nil {
		return err
	}
	fmt.Printf("%s is successfully deleted\n", BinaryName)
	return nil
}

// DockerBuild build container with latest tag
func DockerBuild() error {
	containerWithTag := DockerRegistry + "/" + BinaryName + ":latest"
	fmt.Printf("Image: %s\n", containerWithTag)

	if err := sh.RunV("docker", "build", "--tag", containerWithTag, "."); err != nil {
		return err
	}

	return nil
}

// DockerTestRun test run latest container
func DockerTestRun() error {
	containerWithTag := DockerRegistry + "/" + BinaryName + ":latest"
	fmt.Printf("Image: %s\n", containerWithTag)

	if err := sh.RunV("docker", "container", "run", containerWithTag, "dns", "a", "google.com"); err != nil {
		return err
	}

	return nil
}

// DockerRelease build and push container to the registry
func DockerRelease() error {
	fmt.Printf("Registry: %s\n", DockerRegistry)
	tag, err := getLastGitTag()
	if err != nil {
		return err
	}
	fmt.Printf("Git tag: %s\n", tag)

	containerWithTag := fmt.Sprintf("%s/%s:%s", DockerRegistry, BinaryName, tag)

	ver := fmt.Sprintf("VERSION=%s", tag)

	if err := sh.RunV("docker", "build", "--build-arg", ver, "--tag", containerWithTag, "."); err != nil {
		return err
	}

	if err := sh.RunV("docker", "push", containerWithTag); err != nil {
		return err
	}

	return nil
}

// GitHubReleaseDryRun goreleaser dry run
func GitHubReleaseDryRun() error {
	tag, err := getLastGitTag()
	if err != nil {
		return err
	}
	fmt.Printf("Git tag: %s\n", tag)

	_, ok := os.LookupEnv("GITHUB_TOKEN")
	if !ok {
		fmt.Println("env variable GITHUB_TOKEN is not set")
	}

	if err := sh.RunV("goreleaser", "release", "--clean", "--snapshot", "--skip=publish"); err != nil {
		return err
	}
	return nil
}

// GitHubRelease run goreleaser
func GitHubRelease() error {
	tag, err := getLastGitTag()
	if err != nil {
		return err
	}
	fmt.Printf("Git tag: %s\n", tag)

	_, ok := os.LookupEnv("GITHUB_TOKEN")
	if !ok {
		fmt.Println("env variable GITHUB_TOKEN is not set")
	}

	if err := sh.RunV("goreleaser", "release", "--clean"); err != nil {
		return err
	}
	return nil
}

// check that file exists
func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// obtain latest git tag
func getLastGitTag() (string, error) {
	tag, err := sh.Output("git", "describe", "--abbrev=0", "--tags")
	if err != nil {
		return "", fmt.Errorf("get latest git tag: %w", err)
	}
	return tag, nil
}
