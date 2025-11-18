package main

import (
	"context"
	"log"

	"os"

	"github.com/google/go-github/v57/github"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Repos []Repo `yaml:"repos"`
}

type Repo struct {
	Name           string `yaml:"name"`
	Owner          string `yaml:"owner"`
	CurrentVersion string `yaml:"currentVersion"`
	ChangelogFile  string `yaml:"changelogFile"`
}

func readConfig(filename string) (*Config, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var config Config
	err = yaml.Unmarshal(content, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func prepareRelaseFile(repo Repo, client *github.Client, ctx context.Context, opts *github.ListOptions) error {
	md := NewMarkdown()
	releases, _, err := client.Repositories.ListReleases(ctx, repo.Owner, repo.Name, opts)
	if err != nil {
		return err
	}
	for _, release := range releases {
		if release.GetTagName() == repo.CurrentVersion {
			md.H2(release.GetTagName())
			md.Text(release.GetBody())
			md.HR()
			break
		}
		md.H2(release.GetTagName())
		md.Text(release.GetBody())
		md.HR()
	}
	return md.SaveToFile(repo.ChangelogFile)
}

func main() {
	var err error
	client := github.NewClient(nil)
	ctx := context.Background()

	config, err := readConfig("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	opts := &github.ListOptions{
		Page:    1,
		PerPage: 30,
	}

	for _, repo := range config.Repos {
		log.Printf("Preparing release file for %s\n", repo.Name)
		err = prepareRelaseFile(repo, client, ctx, opts)
		if err != nil {
			log.Fatal(err)
		}
	}
}
