package branch

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/pulumi/pulumi-go-provider/infer"
)

// Branch is created on the CN over the MySQL protocol.
type Branch struct{}

const defaultWithData = true

type BranchArgs struct {
	SourceDatabase string   `pulumi:"sourceDatabase" provider:"replaceOnChanges"`
	BranchName     *string  `pulumi:"branchName,optional" provider:"replaceOnChanges"`
	WithData       *bool    `pulumi:"withData,optional" provider:"replaceOnChanges"`
	IncludeTables  []string `pulumi:"includeTables,optional" provider:"replaceOnChanges"`
	ExcludeTables  []string `pulumi:"excludeTables,optional" provider:"replaceOnChanges"`
}

type BranchState struct {
	BranchArgs

	BranchDbName string  `pulumi:"branchDbName"`
	ForkTso      string  `pulumi:"forkTso"`
	Status       string  `pulumi:"status"`
	CreateTime   string  `pulumi:"createTime"`
	CreateMillis float64 `pulumi:"createMillis"`
	ForkedFrom   string  `pulumi:"forkedFrom"`
}

func (b *Branch) Annotate(a infer.Annotator) {
	a.SetToken("drds/polardbxBranch", "PolardbxBranch")
	a.Describe(b, "Creates a PolarDB-X database branch using an explicit database provider.")
}

func (b *BranchArgs) Annotate(a infer.Annotator) {
	a.Describe(&b.SourceDatabase, "Database to branch on the connected instance.")
	a.Describe(&b.BranchName, "Unique branch name. A name is generated when omitted.")
	a.Describe(&b.WithData, "Copy data by default. Set to false for schema only.")
	a.Describe(&b.IncludeTables, "Only include these tables.")
	a.Describe(&b.ExcludeTables, "Exclude these tables.")
	a.SetDefault(&b.WithData, defaultWithData)
}

// Scope lookup to the same source database as create and delete.
func showBranches(ctx context.Context, db *sql.DB, sourceDb string) ([]map[string]string, error) {
	ident, err := quoteIdent(sourceDb)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, "SHOW BRANCHES ON "+ident)
	if err != nil {
		return nil, fmt.Errorf("listing branches: %w", err)
	}
	defer rows.Close()
	return scanRowsLoose(rows)
}

func rowBranchName(m map[string]string) string {
	return pick(m, "BRANCH_NAME", "NAME", "BRANCH")
}

func (s *BranchState) fillFromRow(m map[string]string) {
	s.BranchDbName = pick(m, "ENTRY_SCHEMA", "ENTRY_DB", "BRANCH_SCHEMA", "SCHEMA")
	s.ForkTso = pick(m, "FORK_TSO", "TSO")
	s.Status = pick(m, "STATUS", "STATE")
	s.CreateTime = pick(m, "CREATE_TIME", "CREATED_TIME", "GMT_CREATED")
	s.ForkedFrom = m["FORKED_FROM"]

}

func findBranch(ctx context.Context, db *sql.DB, source, name string) (map[string]string, error) {
	rows, err := showBranches(ctx, db, source)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if strings.EqualFold(rowBranchName(row), name) {
			return row, nil
		}
	}
	return nil, nil
}

func waitForBranch(ctx context.Context, db *sql.DB, source, name string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		row, err := findBranch(ctx, db, source, name)
		if err != nil {
			return nil, err
		}
		if row != nil && strings.EqualFold(pick(row, "STATUS", "STATE"), "RUNNING") && pick(row, "ENTRY_SCHEMA", "ENTRY_DB", "BRANCH_SCHEMA", "SCHEMA") != "" {
			return row, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for branch %s/%s to become available: %w", source, name, ctx.Err())
		case <-ticker.C:
		}
	}
}

func (Branch) Create(
	ctx context.Context, req infer.CreateRequest[BranchArgs],
) (infer.CreateResponse[BranchState], error) {
	args := req.Inputs
	if req.DryRun {
		return infer.CreateResponse[BranchState]{Output: BranchState{BranchArgs: args}}, nil
	}
	name := strOr(args.BranchName, "")
	if args.BranchName == nil {
		name = "br_" + strings.ToLower(rand.Text())
	}
	query, err := args.createStatement(name)
	if err != nil {
		return infer.CreateResponse[BranchState]{}, err
	}
	db, err := getDB(ctx)
	if err != nil {
		return infer.CreateResponse[BranchState]{}, err
	}
	start := time.Now()
	if _, err := db.ExecContext(ctx, query); err != nil {
		return infer.CreateResponse[BranchState]{}, fmt.Errorf("creating branch: %w", err)
	}
	state := BranchState{BranchArgs: args, CreateMillis: float64(time.Since(start).Microseconds()) / 1000}
	state.BranchName = &name
	response := infer.CreateResponse[BranchState]{ID: args.SourceDatabase + "/" + name, Output: state}
	row, err := waitForBranch(ctx, db, args.SourceDatabase, name)
	if err != nil {
		return response, infer.ResourceInitFailedError{Reasons: []string{err.Error()}}
	}
	response.Output.fillFromRow(row)
	return response, nil
}

func (Branch) Read(
	ctx context.Context, req infer.ReadRequest[BranchArgs, BranchState],
) (infer.ReadResponse[BranchArgs, BranchState], error) {
	source, name, err := parseID(req.ID)
	if err != nil {
		return infer.ReadResponse[BranchArgs, BranchState]{}, err
	}
	inputs := req.Inputs
	if inputs.SourceDatabase == "" {
		inputs = req.State.BranchArgs
		if inputs.SourceDatabase == "" {
			inputs.SourceDatabase = source
			inputs.BranchName = &name
		}
	}
	if inputs.SourceDatabase != source || (inputs.BranchName != nil && *inputs.BranchName != name) {
		return infer.ReadResponse[BranchArgs, BranchState]{}, errors.New("resource ID does not match branch inputs")
	}
	db, err := getDB(ctx)
	if err != nil {
		return infer.ReadResponse[BranchArgs, BranchState]{}, err
	}
	row, err := findBranch(ctx, db, source, name)
	if err != nil || row == nil {
		return infer.ReadResponse[BranchArgs, BranchState]{}, err
	}
	state := BranchState{BranchArgs: inputs, CreateMillis: req.State.CreateMillis}
	state.BranchName = &name
	state.fillFromRow(row)
	return infer.ReadResponse[BranchArgs, BranchState]{ID: req.ID, Inputs: inputs, State: state}, nil
}

func parseID(id string) (string, string, error) {
	source, name, ok := strings.Cut(id, "/")
	if !ok || !identRe.MatchString(source) || !identRe.MatchString(name) || len(name) > 64 {
		return "", "", fmt.Errorf("invalid branch ID %q, expected source/branch", id)
	}
	return source, name, nil
}

func (Branch) Delete(
	ctx context.Context, req infer.DeleteRequest[BranchState],
) (infer.DeleteResponse, error) {
	source, name, err := parseID(req.ID)
	if err != nil {
		return infer.DeleteResponse{}, err
	}
	srcIdent, err := quoteIdent(source)
	if err != nil {
		return infer.DeleteResponse{}, err
	}
	nameIdent, err := quoteIdent(name)
	if err != nil {
		return infer.DeleteResponse{}, err
	}
	db, err := getDB(ctx)
	if err != nil {
		return infer.DeleteResponse{}, err
	}
	_, err = db.ExecContext(ctx, "DROP BRANCH "+nameIdent+" FROM "+srcIdent)
	if err != nil {
		var dbErr *mysql.MySQLError
		if errors.As(err, &dbErr) && strings.Contains(strings.ToLower(dbErr.Message),
			strings.ToLower("Branch not found: "+name+" on database "+source)) {
			return infer.DeleteResponse{}, nil
		}
		return infer.DeleteResponse{}, fmt.Errorf("dropping branch: %w", err)
	}
	return infer.DeleteResponse{}, nil
}
