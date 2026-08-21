package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/cleaner"
	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/model"
	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/scanner"
	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

func main() {
	var (
		scanPath  string
		olderThan string
		types     []string
		dryRun    bool
		workers   int
		maxDepth  int
	)

	rootCmd := &cobra.Command{
		Use:   "repo-vacuum [path]",
		Short: "Limpador inteligente de artefatos e caches de desenvolvimento (node_modules, target, venv, dist)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetPath := "."
			if len(args) > 0 {
				targetPath = args[0]
			} else if scanPath != "" {
				targetPath = scanPath
			}

			dur, err := parseDuration(olderThan)
			if err != nil {
				return err
			}

			sc := scanner.New(scanner.ScanOptions{
				RootPath:     targetPath,
				MaxDepth:     maxDepth,
				OlderThan:    dur,
				Workers:      workers,
				AllowedTypes: parseTypes(types),
			})

			p := tea.NewProgram(tui.NewModel(sc), tea.WithAltScreen())
			_, err = p.Run()
			return err
		},
	}

	rootCmd.PersistentFlags().StringVarP(&scanPath, "path", "p", "", "Caminho raiz para escanear (padrão: diretório atual)")
	rootCmd.PersistentFlags().StringVar(&olderThan, "older-than", "", "Filtrar por artefatos não modificados há mais de (ex: 24h, 7d, 30d)")
	rootCmd.PersistentFlags().StringSliceVarP(&types, "type", "t", nil, "Filtrar por tipos específicos (node_modules, target, venv, dist/build, pycache, gradle)")
	rootCmd.PersistentFlags().IntVarP(&workers, "workers", "w", 8, "Número de workers concorrentes para escanear")
	rootCmd.PersistentFlags().IntVar(&maxDepth, "max-depth", 10, "Profundidade máxima de diretórios")

	// Subcommand: scan
	scanCmd := &cobra.Command{
		Use:   "scan [path]",
		Short: "Escaneia e exibe relatório em tabela de espaço ocupado sem abrir a TUI",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetPath := "."
			if len(args) > 0 {
				targetPath = args[0]
			} else if scanPath != "" {
				targetPath = scanPath
			}

			dur, _ := parseDuration(olderThan)
			sc := scanner.New(scanner.ScanOptions{
				RootPath:     targetPath,
				MaxDepth:     maxDepth,
				OlderThan:    dur,
				Workers:      workers,
				AllowedTypes: parseTypes(types),
			})

			fmt.Println("🔍 Escaneando diretórios...")
			entries, err := sc.Scan(context.Background())
			if err != nil {
				return err
			}

			if len(entries) == 0 {
				fmt.Println("Nenhum artefato encontrado.")
				return nil
			}

			var totalBytes int64
			typeSummary := make(map[model.ArtifactType]int64)

			fmt.Printf("\n%-12s %-12s %-12s %s\n", "TIPO", "TAMANHO", "MODIFICADO", "CAMINHO")
			fmt.Println("----------------------------------------------------------------------")
			for _, e := range entries {
				totalBytes += e.SizeBytes
				typeSummary[e.Type] += e.SizeBytes
				fmt.Printf("%-12s %-12s %-12s %s\n",
					e.Type,
					model.HumanSize(e.SizeBytes),
					e.LastModified.Format("02/01/2006"),
					e.Path,
				)
			}
			fmt.Println("----------------------------------------------------------------------")
			fmt.Printf("Total: %d artefatos | %s recuperáveis\n\n", len(entries), model.HumanSize(totalBytes))

			fmt.Println("📊 Resumo por categoria:")
			for t, size := range typeSummary {
				fmt.Printf("  • %-12s: %s\n", t, model.HumanSize(size))
			}
			return nil
		},
	}

	// Subcommand: clean
	cleanCmd := &cobra.Command{
		Use:   "clean [path]",
		Short: "Executa limpeza em lote diretamente pela linha de comando",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetPath := "."
			if len(args) > 0 {
				targetPath = args[0]
			} else if scanPath != "" {
				targetPath = scanPath
			}

			dur, _ := parseDuration(olderThan)
			sc := scanner.New(scanner.ScanOptions{
				RootPath:     targetPath,
				MaxDepth:     maxDepth,
				OlderThan:    dur,
				Workers:      workers,
				AllowedTypes: parseTypes(types),
			})

			entries, err := sc.Scan(context.Background())
			if err != nil {
				return err
			}

			if len(entries) == 0 {
				fmt.Println("Nenhum artefato para limpar.")
				return nil
			}

			if dryRun {
				fmt.Printf("🔍 [DRY-RUN] Simulando limpeza de %d artefatos...\n", len(entries))
			} else {
				fmt.Printf("🗑️  Limpando %d artefatos...\n", len(entries))
			}

			res := cleaner.Clean(context.Background(), entries, dryRun, workers)
			fmt.Printf("\nResultado:\n")
			fmt.Printf("• Pastas processadas: %d\n", res.TotalDeleted)
			fmt.Printf("• Espaço liberado: %s\n", model.HumanSize(res.BytesFreed))
			if res.Failed > 0 {
				fmt.Printf("• Erros: %d\n", res.Failed)
				for _, msg := range res.Errors {
					fmt.Println("  -", msg)
				}
			}
			return nil
		},
	}
	cleanCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simula a limpeza sem apagar nada em disco")

	rootCmd.AddCommand(scanCmd, cleanCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func parseDuration(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	if len(s) > 1 && s[len(s)-1] == 'd' {
		var days int
		if _, err := fmt.Sscanf(s, "%dd", &days); err == nil {
			return time.Duration(days) * 24 * time.Hour, nil
		}
	}
	return time.ParseDuration(s)
}

func parseTypes(ts []string) []model.ArtifactType {
	if len(ts) == 0 {
		return nil
	}
	var res []model.ArtifactType
	for _, t := range ts {
		res = append(res, model.ArtifactType(t))
	}
	return res
}
