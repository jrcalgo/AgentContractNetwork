package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	head := &cobra.Command{Use: "head", Short: "Inspect the signed head chain"}
	show := &cobra.Command{
		Use:   "show",
		Short: "Show current head from KV",
		RunE: func(cmd *cobra.Command, args []string) error {
			rc, err := loadRuntime(true)
			if err != nil {
				return err
			}
			defer rc.Close()
			h, rev, err := rc.Store.GetHead(context.Background())
			if err != nil {
				return err
			}
			if h == nil {
				if flagJSON {
					return emitJSON("head.show", true, map[string]any{"head": nil}, nil)
				}
				fmt.Println("no head yet")
				return nil
			}
			if flagJSON {
				return emitJSON("head.show", true, map[string]any{"head": h, "rev": rev}, nil)
			}
			fmt.Printf("height=%d head=%s commit=%s class=%s proposal=%s\n", h.Height, h.Head, h.Commit, h.Class, h.ProposalID)
			return nil
		},
	}
	head.AddCommand(show)
	rootCmd.AddCommand(head)
}
