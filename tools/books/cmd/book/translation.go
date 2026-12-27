package main

import (
	"fmt"
	"os"

	"git.alwaldend.com/alwaldend/src/tools/books/internal/translation"
	"github.com/spf13/cobra"
)

// translationCommand binds one operation to its own language pair and workspace.
func translationCommand(op, description string) *cobra.Command {
	var o translation.Options
	cmd := &cobra.Command{
		Use: op, Short: description, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("through-entry") && o.ThroughEntry == "" {
				return fmt.Errorf("--through-entry requires a final entry ID")
			}
			if root := os.Getenv("BUILD_WORKSPACE_DIRECTORY"); root != "" {
				if err := os.Chdir(root); err != nil {
					return fmt.Errorf("enter workspace: %w", err)
				}
			}
			if op == "advance" && o.At != "" {
				o.Chunk = cmd.InOrStdin()
			}
			if err := translation.Run(cmd.Context(), cmd.OutOrStdout(), op, o); err != nil {
				return fmt.Errorf("%s translations: %w", op, err)
			}
			return nil
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&o.Book, "book", "", "repository-relative package containing files.json")
	flags.StringVar(&o.From, "from", "", "source language tag")
	flags.StringVar(&o.To, "to", "", "target language tag")
	flags.StringVar(&o.Work, "work", "", "scratch directory for this book and language pair")
	if op == "separators" {
		flags.StringVar(&o.Input, "input", "", "entry comparison directory with metadata, text and alignment")
		flags.StringVar(&o.Decisions, "decisions", "", "check the recorded reasons for each differing separator group")
	}
	if op == "compare" {
		flags.StringVar(&o.PriorWork, "prior-work", "", "verify a previous publication and display an aligned source revision")
	}
	if op == "concordance" {
		flags.StringVar(&o.Entry, "entry", "", "first entry ID in the search range")
		flags.IntVar(&o.Limit, "limit", 0, "required number of consecutive entries starting at --entry")
		flags.StringArrayVar(&o.Terms, "term", nil, "literal text in either language (case-insensitive, repeat for alternatives)")
	} else if op != "status" && op != "package" && op != "verify" && op != "advance" {
		flags.StringVar(&o.Entry, "entry", "", "explicit entry ID for review or revision")
	}
	if op == "stats" {
		flags.StringArrayVar(&o.Sessions, "session", nil, "role=path to a dedicated Codex session JSONL (repeatable)")
		flags.StringVar(&o.StartTime, "start-time", "", "begin measuring elapsed time and token usage at this RFC 3339 timestamp")
		flags.StringVar(&o.EndTime, "end-time", "", "measure through this RFC 3339 timestamp (requires --start-time)")
		flags.IntVar(&o.Limit, "limit", 10, "number of entries starting at --entry")
	}
	if op == "prepare" {
		flags.BoolVar(&o.Stage, "stage", false, "prepare a reviewed group from --entry, with optional --input directory of corrections")
		flags.BoolVar(&o.LocalRepair, "local-repair", false, "preserve verified reading for an aligned, local correction supplied with --entry and --input")
	}
	if op == "preview" {
		flags.BoolVar(&o.Continuity, "context", false, "include continuity and opening glossary matches for the first entry")
	}
	if op == "prepare" || op == "readback" || op == "preview" || op == "sample" {
		flags.IntVar(&o.Limit, "limit", 1, "number of consecutive entries starting at --entry")
	}
	if op == "sample" {
		flags.StringVar(&o.Request, "flag", "", "send findings for this Sample token to the independent reviewer")
		flags.StringArrayVar(&o.Findings, "finding", nil, "block=problem for the flagged sample (repeatable)")
		flags.StringVar(&o.Checked, "checked", "", "confirm a verified Sample token before requesting the next pair")
		flags.DurationVar(&o.Wait, "wait", 0, "wait up to this duration for the next approved sample")
	}
	if op == "submit" {
		flags.BoolVar(&o.Partial, "partial", false, "share a draft chunk and pick up corrections without requesting validation")
	}
	if op == "advance" {
		flags.StringVar(&o.At, "at", "", "Advance token for the Markdown chunk on stdin")
		flags.StringArrayVar(&o.Fixes, "fix", nil, "TOKEN=replacement for a returned Fix token (repeatable)")
	}
	if op == "next" || op == "advance" || op == "review" {
		flags.IntVar(&o.Limit, "limit", translation.DefaultRange, "maximum new blocks to display")
		flags.StringVar(&o.ThroughEntry, "through-entry", "", "last unpublished entry for a translator or review --next batch requiring blind checks")
	}
	if op == "next" {
		flags.StringArrayVar(&o.Findings, "finding", nil, "block=correction for the inspected checkpoint (repeatable)")
		flags.StringVar(&o.Role, "role", "", "translator, reviewer or uploader")
	}
	if op == "next" || op == "review" {
		flags.DurationVar(&o.Wait, "wait", 0, "wait up to this duration for work")
		flags.StringVar(&o.Checkpoint, "checkpoint", "", "save inspected Through line for --entry before waiting")
	}
	if op == "compare" {
		flags.StringVar(&o.Checkpoint, "checkpoint", "", "save the exact Through line after reading its blocks")
		flags.BoolVar(&o.Resume, "resume", false, "show edits and unread blocks since the saved checkpoint")
		flags.DurationVar(&o.Wait, "wait", 0, "wait for the first requested draft block (e.g. 3m)")
		flags.IntVar(&o.Start, "start", 1, "first draft block to compare (one-based)")
		flags.IntVar(&o.Limit, "limit", 100, "maximum new blocks to show, excluding edits and context")
	}
	if op == "validate" {
		flags.BoolVar(&o.Hints, "hints", false, "include optional entry diagnostics about pronouns and short quotes")
		flags.BoolVar(&o.Batch, "batch", false, "recheck pending reviews and compare passages across entries")
		flags.BoolVar(&o.Accept, "accept", false, "acknowledge diagnostics and stage the draft for bilingual review")
	}
	if op == "review" {
		flags.BoolVar(&o.Next, "next", false, "check submitted text locally and return the next independent review task")
		flags.BoolVar(&o.Recover, "recover", false, "offer an unconfirmed range after interruption with --next")
		flags.BoolVar(&o.FullRead, "full-read", false, "attest an independent full read instead of checkpoint coverage")
		flags.StringVar(&o.Request, "request", "", "fingerprint, blind objection or coordinated decision requiring corrections")
		flags.StringVar(&o.Dismiss, "dismiss", "", "resolve a blind Objection token without changing the approved translation")
		flags.BoolVar(&o.Reopen, "reopen", false, "withdraw an unpublished approval with --entry, --request and --finding")
		flags.StringArrayVar(&o.Findings, "finding", nil, "block=correction for --request, zero for heading (repeatable)")
		flags.StringVar(&o.Approve, "approve", "", "fingerprint or coordinated decision checked by the independent reviewer")
	}
	if op == "verify" {
		flags.StringVar(&o.SourceEPUB, "source-epub", "", "original EPUB path")
	}
	if op == "verify" || op == "package" {
		flags.StringVar(&o.TargetEPUB, "target-epub", "", "translation EPUB path")
	}
	if op == "verify" || op == "package" || op == "status" {
		flags.StringVar(&o.Duplicates, "duplicates", "", "JSON mapping of excluded IDs to retained entries")
	}
	if op == "scan" {
		flags.IntVar(&o.Limit, "limit", 0, "inspect the next N untranslated entries, or all originals by default")
	}
	if op == "replace" || op == "prepare" {
		flags.StringVar(&o.Input, "input", "", "corrected Markdown with source URL")
	}
	if op == "replace" || op == "normalize" {
		flags.BoolVar(&o.Accept, "accept", false, "publish exact source previews through the selected writer")
	}
	if op == "publish" || op == "normalize" || op == "replace" {
		flags.StringVar(&o.Writer, "writer", "", "executable script from the owning upload target")
	}
	if op == "publish" {
		flags.IntVar(&o.Limit, "limit", 1, "exact entry count starting at --entry, including any already published prefix")
		flags.BoolVar(&o.RequireSamples, "require-samples", false, "require current blind checks for the entire release")
	}
	if op == "normalize" {
		flags.IntVar(&o.Limit, "limit", 10, "maximum entries in this batch")
	}
	return cmd
}
