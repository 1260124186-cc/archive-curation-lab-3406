package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"example.com/archive-curation-lab/internal/app"
	"example.com/archive-curation-lab/internal/intake"
)

func Run(args []string, output io.Writer) error {
	application := app.New(time.Now)
	if len(args) < 2 {
		return fmt.Errorf("usage: archivectl intake|workflow")
	}
	switch args[1] {
	case "workflow":
		return runWorkflow(application, args[2:], output)
	case "intake":
		return runIntake(application, args[2:], output)
	case "search":
		return runSearch(application, args[2:], output)
	default:
		return fmt.Errorf("unknown command %q", args[1])
	}
}

func runWorkflow(application *app.Application, args []string, output io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("workflow name is required")
	}
	switch args[0] {
	case "intake":
		record, err := application.IntakeWorkflow()
		if err == nil {
			_, _ = fmt.Fprintf(output, "intake complete %s\n", record.ID)
		}
		return err
	case "review":
		record, err := application.ReviewWorkflow()
		if err == nil {
			_, _ = fmt.Fprintf(output, "review accepted %s\n", record.ID)
		}
		return err
	case "publish":
		publication, err := application.PublishWorkflow()
		if err == nil {
			_, _ = fmt.Fprintf(output, "publish complete %s\n", publication.ID)
		}
		return err
	default:
		return fmt.Errorf("unknown workflow %q", args[0])
	}
}

func runIntake(application *app.Application, args []string, output io.Writer) error {
	values := parseFlags(args)
	record, err := application.Intake.Submit(intake.NormalizeTitle(values["title"]), values["source"], intake.NormalizeSummary(values["summary"]), intake.SplitTags(values["tags"]))
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(output, "record accepted %s\n", record.ID)
	return nil
}

func runSearch(application *app.Application, args []string, output io.Writer) error {
	_, _ = fmt.Fprintln(output, strings.Join(args, " "))
	return nil
}

func parseFlags(args []string) map[string]string {
	values := map[string]string{}
	for index := 0; index+1 < len(args); index += 2 {
		values[strings.TrimPrefix(args[index], "--")] = args[index+1]
	}
	return values
}
