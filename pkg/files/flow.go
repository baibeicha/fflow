package files

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// ExecuteSteps processes a sequence of pipeline steps against the provided context.
func ExecuteSteps(execCtx context.Context, ctx *FlowContext, steps []PipelineStep, onProgress func(action string, current, total int)) error {
	for _, step := range steps {
		select {
		case <-execCtx.Done():
			return execCtx.Err()
		default:
		}

		args := make(map[string]string)
		for k, v := range step.Args {
			args[k] = interpolate(v, ctx.Vars)
		}

		total := len(ctx.Files)
		progressCount := 0
		var mu sync.Mutex

		onProg := func() {
			mu.Lock()
			progressCount++
			cur := progressCount
			mu.Unlock()
			if onProgress != nil {
				onProgress(step.Action, cur, total)
			}
		}

		var err error
		var stats *TransferStats
		var newFiles []FileInfo

		switch step.Action {
		case "copy":
			destDirs := strings.Split(args["dest"], ",")
			rewrite := args["rewrite"] == "true"
			newFiles, stats, err = TransferFiles(ctx.Files, destDirs, false, rewrite, "Copy", onProg)
		case "move":
			destDirs := strings.Split(args["dest"], ",")
			rewrite := args["rewrite"] == "true"
			newFiles, stats, err = TransferFiles(ctx.Files, destDirs, true, rewrite, "Copy", onProg)
		case "delete":
			newFiles, stats, err = DeleteFiles(ctx.Files, onProg)
		case "rename":
			newFiles, stats, err = RenameFiles(ctx.Files, args["search"], args["replace"], args["prefix"], args["suffix"], onProg)
		case "ext":
			newFiles, stats, err = ChangeExtension(ctx.Files, args["to"], onProg)
		case "zip":
			newFiles, stats, err = CreateZip(ctx.Files, args["output"], onProg)
		case "cmd":
			newFiles, stats, err = ExecuteCommandOnFiles(ctx.Files, args["exec"], onProg)
		case "filter":
			newFiles, stats, err = FilterFiles(ctx.Files, args, onProg)
		case "var":
			ctx.Vars[args["name"]] = args["value"]
			if step.Export {
				ctx.ExportedKeys[args["name"]] = struct{}{}
			}
			if onProgress != nil {
				onProgress("var", 1, 1)
			}
			continue
		default:
			return fmt.Errorf("unknown flow action: %s", step.Action)
		}

		if err != nil {
			return err
		}

		if stats != nil {
			ctx.Stats.Add(stats)
		}
		if newFiles != nil {
			ctx.Files = newFiles
		}

		if len(ctx.Files) == 0 && step.Action != "delete" && step.Action != "var" {
			break
		}
	}

	return nil
}

// interpolate replaces variables in the template string using the provided context variables map.
func interpolate(val string, vars map[string]string) string {
	res := val
	for k, v := range vars {
		res = strings.ReplaceAll(res, "${"+k+"}", v)
	}
	return res
}
